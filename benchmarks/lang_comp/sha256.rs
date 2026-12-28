use std::env;

// SHA-256 on the CPU's SHA-2 instructions, the same kernel the `sha2` crate
// selects on these targets.

const K: [u32; 64] = [
    0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5,
    0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
    0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3,
    0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
    0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc,
    0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
    0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7,
    0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
    0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13,
    0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
    0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3,
    0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
    0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5,
    0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
    0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208,
    0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
];

// One SHA256H/H2 pair covers four rounds, so 16 groups make a block. SU0/SU1
// prepare the schedule three groups ahead of the rounds that consume it, which
// is why they stop after group 11.
#[cfg(target_arch = "aarch64")]
#[target_feature(enable = "sha2")]
unsafe fn sha256_blocks_hw(state: &mut [u32; 8], data: &[u8]) {
    use std::arch::aarch64::*;

    let mut state0 = vld1q_u32(state.as_ptr());
    let mut state1 = vld1q_u32(state.as_ptr().add(4));

    let mut off = 0;
    while off + 64 <= data.len() {
        let abef_save = state0;
        let cdgh_save = state1;

        let p = data.as_ptr().add(off);
        let mut msg = [
            vreinterpretq_u32_u8(vrev32q_u8(vld1q_u8(p))),
            vreinterpretq_u32_u8(vrev32q_u8(vld1q_u8(p.add(16)))),
            vreinterpretq_u32_u8(vrev32q_u8(vld1q_u8(p.add(32)))),
            vreinterpretq_u32_u8(vrev32q_u8(vld1q_u8(p.add(48)))),
        ];

        let mut tmp = vaddq_u32(msg[0], vld1q_u32(K.as_ptr()));
        for g in 0..16 {
            let tmp_next = if g < 15 {
                vaddq_u32(msg[(g + 1) & 3], vld1q_u32(K.as_ptr().add(4 * (g + 1))))
            } else {
                tmp
            };
            if g < 12 {
                msg[g & 3] = vsha256su0q_u32(msg[g & 3], msg[(g + 1) & 3]);
            }
            let tmp2 = state0;
            state0 = vsha256hq_u32(state0, state1, tmp);
            state1 = vsha256h2q_u32(state1, tmp2, tmp);
            if g < 12 {
                msg[g & 3] = vsha256su1q_u32(msg[g & 3], msg[(g + 2) & 3], msg[(g + 3) & 3]);
            }
            tmp = tmp_next;
        }

        state0 = vaddq_u32(state0, abef_save);
        state1 = vaddq_u32(state1, cdgh_save);
        off += 64;
    }

    vst1q_u32(state.as_mut_ptr(), state0);
    vst1q_u32(state.as_mut_ptr().add(4), state1);
}

// SHA-NI holds the state as ABEF/CDGH instead of A..H, so it is shuffled into
// that layout on entry and back on exit. Each SHA256RNDS2 does two rounds.
#[cfg(target_arch = "x86_64")]
#[target_feature(enable = "sha,ssse3,sse4.1")]
unsafe fn sha256_blocks_hw(state: &mut [u32; 8], data: &[u8]) {
    use std::arch::x86_64::*;

    let mask = _mm_set_epi64x(0x0c0d0e0f08090a0bu64 as i64, 0x0405060700010203u64 as i64);

    let mut tmp = _mm_loadu_si128(state.as_ptr() as *const __m128i);
    let mut state1 = _mm_loadu_si128(state.as_ptr().add(4) as *const __m128i);

    tmp = _mm_shuffle_epi32(tmp, 0xB1);
    state1 = _mm_shuffle_epi32(state1, 0x1B);
    let mut state0 = _mm_alignr_epi8(tmp, state1, 8);
    state1 = _mm_blend_epi16(state1, tmp, 0xF0);

    let mut off = 0;
    while off + 64 <= data.len() {
        let abef_save = state0;
        let cdgh_save = state1;

        let p = data.as_ptr().add(off) as *const __m128i;
        let mut msg = [
            _mm_shuffle_epi8(_mm_loadu_si128(p), mask),
            _mm_shuffle_epi8(_mm_loadu_si128(p.add(1)), mask),
            _mm_shuffle_epi8(_mm_loadu_si128(p.add(2)), mask),
            _mm_shuffle_epi8(_mm_loadu_si128(p.add(3)), mask),
        ];

        for g in 0..16 {
            let mut m = _mm_add_epi32(msg[g & 3], _mm_loadu_si128(K.as_ptr().add(4 * g) as *const __m128i));
            state1 = _mm_sha256rnds2_epu32(state1, state0, m);
            if (3..15).contains(&g) {
                let carry = _mm_alignr_epi8(msg[g & 3], msg[(g + 3) & 3], 4);
                msg[(g + 1) & 3] = _mm_add_epi32(msg[(g + 1) & 3], carry);
                msg[(g + 1) & 3] = _mm_sha256msg2_epu32(msg[(g + 1) & 3], msg[g & 3]);
            }
            m = _mm_shuffle_epi32(m, 0x0E);
            state0 = _mm_sha256rnds2_epu32(state0, state1, m);
            if (1..13).contains(&g) {
                msg[(g + 3) & 3] = _mm_sha256msg1_epu32(msg[(g + 3) & 3], msg[g & 3]);
            }
        }

        state0 = _mm_add_epi32(state0, abef_save);
        state1 = _mm_add_epi32(state1, cdgh_save);
        off += 64;
    }

    tmp = _mm_shuffle_epi32(state0, 0x1B);
    state1 = _mm_shuffle_epi32(state1, 0xB1);
    state0 = _mm_blend_epi16(tmp, state1, 0xF0);
    state1 = _mm_alignr_epi8(state1, tmp, 8);

    _mm_storeu_si128(state.as_mut_ptr() as *mut __m128i, state0);
    _mm_storeu_si128(state.as_mut_ptr().add(4) as *mut __m128i, state1);
}

// There is deliberately no scalar fallback: this benchmark compares hardware
// implementations, and quietly dropping to scalar rounds would measure
// something else entirely. main checks the CPU once and gives up if it cannot.
#[cfg(not(any(target_arch = "aarch64", target_arch = "x86_64")))]
compile_error!("no SHA-2 instructions for this target");

fn sha256_blocks(state: &mut [u32; 8], data: &[u8]) {
    unsafe { sha256_blocks_hw(state, data) };
}

#[derive(Clone, Copy)]
struct Sha256 {
    h: [u32; 8],
    buf: [u8; 64],
    buf_len: usize,
    total: u64,
}

impl Sha256 {
    fn new() -> Sha256 {
        Sha256 {
            h: [
                0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
                0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19,
            ],
            buf: [0u8; 64],
            buf_len: 0,
            total: 0,
        }
    }

    fn update(&mut self, data: &[u8]) {
        self.total = self.total.wrapping_add(data.len() as u64);
        let mut data = data;
        if self.buf_len > 0 {
            let n = std::cmp::min(64 - self.buf_len, data.len());
            self.buf[self.buf_len..self.buf_len + n].copy_from_slice(&data[..n]);
            self.buf_len += n;
            data = &data[n..];
            if self.buf_len < 64 {
                return;
            }
            let block = self.buf;
            sha256_blocks(&mut self.h, &block);
            self.buf_len = 0;
        }
        let whole = data.len() - data.len() % 64;
        if whole > 0 {
            sha256_blocks(&mut self.h, &data[..whole]);
            data = &data[whole..];
        }
        self.buf[..data.len()].copy_from_slice(data);
        self.buf_len = data.len();
    }

    fn digest(&self) -> [u8; 32] {
        let mut s = *self;
        let bit_len = s.total.wrapping_mul(8);
        s.update(&[0x80u8]);
        let zeros = [0u8; 64];
        if s.buf_len > 56 {
            let n = 64 - s.buf_len;
            s.update(&zeros[..n]);
        }
        let n = 56 - s.buf_len;
        s.update(&zeros[..n]);
        let mut len_bytes = [0u8; 8];
        for i in 0..8 {
            len_bytes[i] = (bit_len >> (56 - 8 * i)) as u8;
        }
        s.update(&len_bytes);
        let mut out = [0u8; 32];
        for i in 0..8 {
            out[4 * i] = (s.h[i] >> 24) as u8;
            out[4 * i + 1] = (s.h[i] >> 16) as u8;
            out[4 * i + 2] = (s.h[i] >> 8) as u8;
            out[4 * i + 3] = s.h[i] as u8;
        }
        out
    }
}

fn main() {
    #[cfg(target_arch = "aarch64")]
    if !std::arch::is_aarch64_feature_detected!("sha2") {
        eprintln!("this CPU has no ARMv8 SHA-2 extension");
        std::process::exit(1);
    }
    #[cfg(target_arch = "x86_64")]
    if !(is_x86_feature_detected!("sha")
        && is_x86_feature_detected!("ssse3")
        && is_x86_feature_detected!("sse4.1"))
    {
        eprintln!("this CPU has no SHA-NI");
        std::process::exit(1);
    }

    let mode = env::args().nth(1).unwrap_or_else(|| "bulk".to_string());
    const BULK_LEN: usize = 256 * 1024 * 1024;
    const SMALL_MESSAGES: usize = 4000000;
    const CHUNKED_LEN: usize = 64 * 1024 * 1024;
    const CHUNK_LEN: usize = 7;

    let digest = match mode.as_str() {
        "bulk" => {
            let mut data: Vec<u8> = vec![0u8; BULK_LEN];
            for i in 0..BULK_LEN {
                data[i] = (i % 256) as u8;
            }
            let mut s = Sha256::new();
            s.update(&data);
            s.digest()
        }
        "small" => {
            let mut msg = [0u8; 32];
            let mut acc = [0u8; 32];
            for i in 0..SMALL_MESSAGES {
                for j in 0..8 {
                    msg[j] = ((i >> (8 * j)) & 0xff) as u8;
                }
                let mut s = Sha256::new();
                s.update(&msg);
                let d = s.digest();
                for j in 0..32 {
                    acc[j] ^= d[j];
                }
            }
            acc
        }
        "chunked" => {
            let mut data: Vec<u8> = vec![0u8; CHUNKED_LEN];
            for i in 0..CHUNKED_LEN {
                data[i] = (i % 256) as u8;
            }
            let mut s = Sha256::new();
            let mut rest: &[u8] = &data;
            while !rest.is_empty() {
                let n = std::cmp::min(CHUNK_LEN, rest.len());
                s.update(&rest[..n]);
                rest = &rest[n..];
            }
            s.digest()
        }
        _ => {
            eprintln!("unknown mode: {}", mode);
            std::process::exit(1);
        }
    };

    let mut out = String::with_capacity(64);
    for b in digest.iter() {
        out.push_str(&format!("{:02x}", b));
    }
    println!("{}", out);
}
