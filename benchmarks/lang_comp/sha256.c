#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdint.h>

// SHA-256 using the CPU's SHA-2 instructions: ARMv8 crypto extensions (in every
// Apple Silicon and server-class ARM core) or x86 SHA-NI (Zen 1 onwards, Intel
// from Goldmont/Ice Lake). Both have been standard for well over five years.
// The scalar fallback is only for targets that have neither.

// The instructions are requested per function rather than per compilation:
// Apple clang's -march=native (which this benchmark is built with) turns the
// crypto extensions off, so relying on __ARM_FEATURE_SHA2 would silently
// select the scalar path.
#if defined(__aarch64__)
#define SHA256_ARM64 1
#define SHA256_TARGET __attribute__((target("crypto")))
#include <arm_neon.h>
#elif defined(__x86_64__)
#define SHA256_X86 1
#define SHA256_TARGET __attribute__((target("sha,ssse3,sse4.1")))
#include <immintrin.h>
#else
#define SHA256_TARGET
#endif

static const uint32_t K[64] = {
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
};

typedef struct {
    uint32_t h[8];
    uint8_t buf[64];
    size_t buf_len;
    uint64_t total;
} sha256_t;

#if SHA256_ARM64

// One SHA256H/H2 pair consumes four rounds, so 16 groups cover a block. The
// message schedule runs a group ahead of the rounds that consume it: SU0/SU1
// prepare MSG[g] for the group that reads it 12 rounds later, which is why they
// stop after group 11.
SHA256_TARGET static void sha256_blocks(uint32_t state[8], const uint8_t *data, size_t nblocks) {
    uint32x4_t STATE0 = vld1q_u32(&state[0]);
    uint32x4_t STATE1 = vld1q_u32(&state[4]);

    while (nblocks--) {
        uint32x4_t ABEF_SAVE = STATE0;
        uint32x4_t CDGH_SAVE = STATE1;

        uint32x4_t MSG[4];
        MSG[0] = vreinterpretq_u32_u8(vrev32q_u8(vld1q_u8(data + 0)));
        MSG[1] = vreinterpretq_u32_u8(vrev32q_u8(vld1q_u8(data + 16)));
        MSG[2] = vreinterpretq_u32_u8(vrev32q_u8(vld1q_u8(data + 32)));
        MSG[3] = vreinterpretq_u32_u8(vrev32q_u8(vld1q_u8(data + 48)));

        uint32x4_t TMP = vaddq_u32(MSG[0], vld1q_u32(&K[0]));

#pragma clang loop unroll(full)
        for (int g = 0; g < 16; g++) {
            uint32x4_t TMP_NEXT = TMP;
            if (g < 15) {
                TMP_NEXT = vaddq_u32(MSG[(g + 1) & 3], vld1q_u32(&K[4 * (g + 1)]));
            }
            if (g < 12) {
                MSG[g & 3] = vsha256su0q_u32(MSG[g & 3], MSG[(g + 1) & 3]);
            }
            uint32x4_t TMP2 = STATE0;
            STATE0 = vsha256hq_u32(STATE0, STATE1, TMP);
            STATE1 = vsha256h2q_u32(STATE1, TMP2, TMP);
            if (g < 12) {
                MSG[g & 3] = vsha256su1q_u32(MSG[g & 3], MSG[(g + 2) & 3], MSG[(g + 3) & 3]);
            }
            TMP = TMP_NEXT;
        }

        STATE0 = vaddq_u32(STATE0, ABEF_SAVE);
        STATE1 = vaddq_u32(STATE1, CDGH_SAVE);
        data += 64;
    }

    vst1q_u32(&state[0], STATE0);
    vst1q_u32(&state[4], STATE1);
}

#elif SHA256_X86

// SHA-NI keeps the state as ABEF/CDGH rather than A..H, so the state is
// shuffled into that layout once and back at the end. Each SHA256RNDS2 does
// two rounds, so two of them plus one schedule update cover four rounds.
SHA256_TARGET static void sha256_blocks(uint32_t state[8], const uint8_t *data, size_t nblocks) {
    const __m128i MASK = _mm_set_epi64x(0x0c0d0e0f08090a0bULL, 0x0405060700010203ULL);

    __m128i TMP = _mm_loadu_si128((const __m128i *)&state[0]);
    __m128i STATE1 = _mm_loadu_si128((const __m128i *)&state[4]);

    TMP = _mm_shuffle_epi32(TMP, 0xB1);
    STATE1 = _mm_shuffle_epi32(STATE1, 0x1B);
    __m128i STATE0 = _mm_alignr_epi8(TMP, STATE1, 8);
    STATE1 = _mm_blend_epi16(STATE1, TMP, 0xF0);

    while (nblocks--) {
        __m128i ABEF_SAVE = STATE0;
        __m128i CDGH_SAVE = STATE1;

        __m128i MSG[4];
        MSG[0] = _mm_shuffle_epi8(_mm_loadu_si128((const __m128i *)(data + 0)), MASK);
        MSG[1] = _mm_shuffle_epi8(_mm_loadu_si128((const __m128i *)(data + 16)), MASK);
        MSG[2] = _mm_shuffle_epi8(_mm_loadu_si128((const __m128i *)(data + 32)), MASK);
        MSG[3] = _mm_shuffle_epi8(_mm_loadu_si128((const __m128i *)(data + 48)), MASK);

#pragma clang loop unroll(full)
        for (int g = 0; g < 16; g++) {
            __m128i m = _mm_add_epi32(MSG[g & 3], _mm_loadu_si128((const __m128i *)&K[4 * g]));
            STATE1 = _mm_sha256rnds2_epu32(STATE1, STATE0, m);
            if (g >= 3 && g < 15) {
                __m128i carry = _mm_alignr_epi8(MSG[g & 3], MSG[(g + 3) & 3], 4);
                MSG[(g + 1) & 3] = _mm_add_epi32(MSG[(g + 1) & 3], carry);
                MSG[(g + 1) & 3] = _mm_sha256msg2_epu32(MSG[(g + 1) & 3], MSG[g & 3]);
            }
            m = _mm_shuffle_epi32(m, 0x0E);
            STATE0 = _mm_sha256rnds2_epu32(STATE0, STATE1, m);
            if (g >= 1 && g < 13) {
                MSG[(g + 3) & 3] = _mm_sha256msg1_epu32(MSG[(g + 3) & 3], MSG[g & 3]);
            }
        }

        STATE0 = _mm_add_epi32(STATE0, ABEF_SAVE);
        STATE1 = _mm_add_epi32(STATE1, CDGH_SAVE);
        data += 64;
    }

    TMP = _mm_shuffle_epi32(STATE0, 0x1B);
    STATE1 = _mm_shuffle_epi32(STATE1, 0xB1);
    STATE0 = _mm_blend_epi16(TMP, STATE1, 0xF0);
    STATE1 = _mm_alignr_epi8(STATE1, TMP, 8);

    _mm_storeu_si128((__m128i *)&state[0], STATE0);
    _mm_storeu_si128((__m128i *)&state[4], STATE1);
}

#else
#error "no SHA-2 instructions for this target: the benchmark compares hardware implementations, a scalar fallback would silently measure something else"
#endif

static void sha256_init(sha256_t *s) {
    s->h[0] = 0x6a09e667; s->h[1] = 0xbb67ae85;
    s->h[2] = 0x3c6ef372; s->h[3] = 0xa54ff53a;
    s->h[4] = 0x510e527f; s->h[5] = 0x9b05688c;
    s->h[6] = 0x1f83d9ab; s->h[7] = 0x5be0cd19;
    s->buf_len = 0;
    s->total = 0;
}

static void sha256_update(sha256_t *s, const uint8_t *data, size_t len) {
    s->total += len;
    if (s->buf_len > 0) {
        size_t n = 64 - s->buf_len;
        if (n > len) n = len;
        memcpy(s->buf + s->buf_len, data, n);
        s->buf_len += n;
        data += n;
        len -= n;
        if (s->buf_len < 64) return;
        sha256_blocks(s->h, s->buf, 1);
        s->buf_len = 0;
    }
    if (len >= 64) {
        size_t nblocks = len / 64;
        sha256_blocks(s->h, data, nblocks);
        data += nblocks * 64;
        len -= nblocks * 64;
    }
    memcpy(s->buf, data, len);
    s->buf_len = len;
}

static void sha256_digest(const sha256_t *state, uint8_t out[32]) {
    sha256_t s = *state;
    uint64_t bit_len = s.total * 8;
    static const uint8_t marker = 0x80;
    sha256_update(&s, &marker, 1);
    static const uint8_t zeros[64] = {0};
    if (s.buf_len > 56) {
        sha256_update(&s, zeros, 64 - s.buf_len);
    }
    sha256_update(&s, zeros, 56 - s.buf_len);
    uint8_t len_bytes[8];
    for (int i = 0; i < 8; i++) {
        len_bytes[i] = (uint8_t)(bit_len >> (56 - 8 * i));
    }
    sha256_update(&s, len_bytes, 8);
    for (int i = 0; i < 8; i++) {
        out[4 * i] = (uint8_t)(s.h[i] >> 24);
        out[4 * i + 1] = (uint8_t)(s.h[i] >> 16);
        out[4 * i + 2] = (uint8_t)(s.h[i] >> 8);
        out[4 * i + 3] = (uint8_t)s.h[i];
    }
}

int main(int argc, char **argv) {
    const char *mode = argc > 1 ? argv[1] : "bulk";
    const size_t BULK_LEN = 256 * 1024 * 1024;
    const size_t SMALL_MESSAGES = 4000000;
    const size_t CHUNKED_LEN = 64 * 1024 * 1024;
    const size_t CHUNK_LEN = 7;

    uint8_t digest[32];
    if (!strcmp(mode, "bulk")) {
        uint8_t *data = (uint8_t *)malloc(BULK_LEN);
        if (!data) return 1;
        for (size_t i = 0; i < BULK_LEN; i++) {
            data[i] = (uint8_t)(i & 0xff);
        }
        sha256_t s;
        sha256_init(&s);
        sha256_update(&s, data, BULK_LEN);
        sha256_digest(&s, digest);
        free(data);
    } else if (!strcmp(mode, "small")) {
        uint8_t msg[32] = {0};
        uint8_t acc[32] = {0};
        for (size_t i = 0; i < SMALL_MESSAGES; i++) {
            for (int j = 0; j < 8; j++) {
                msg[j] = (uint8_t)((i >> (8 * j)) & 0xff);
            }
            sha256_t s;
            sha256_init(&s);
            sha256_update(&s, msg, 32);
            sha256_digest(&s, digest);
            for (int j = 0; j < 32; j++) {
                acc[j] ^= digest[j];
            }
        }
        memcpy(digest, acc, 32);
    } else if (!strcmp(mode, "chunked")) {
        uint8_t *data = (uint8_t *)malloc(CHUNKED_LEN);
        if (!data) return 1;
        for (size_t i = 0; i < CHUNKED_LEN; i++) {
            data[i] = (uint8_t)(i & 0xff);
        }
        sha256_t s;
        sha256_init(&s);
        size_t off = 0;
        while (off < CHUNKED_LEN) {
            size_t n = CHUNK_LEN;
            if (n > CHUNKED_LEN - off) n = CHUNKED_LEN - off;
            sha256_update(&s, data + off, n);
            off += n;
        }
        sha256_digest(&s, digest);
        free(data);
    } else {
        fprintf(stderr, "unknown mode: %s\n", mode);
        return 1;
    }

    for (int i = 0; i < 32; i++) {
        printf("%02x", digest[i]);
    }
    printf("\n");
    return 0;
}
