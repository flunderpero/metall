use miniz_oxide::deflate::compress_to_vec;
use miniz_oxide::inflate::decompress_to_vec_with_limit;
use std::env;

const COMPRESS_LEN: usize = 16 * 1024 * 1024;
const DECOMPRESS_LEN: usize = 1024 * 1024;
const DECOMPRESS_PASSES: usize = 400;
const SMALL_MESSAGES: usize = 20000;
const SMALL_LEN: usize = 1024;

const WORDS: [&str; 16] = [
    "the", "quick", "brown", "fox", "jumps", "over", "lazy", "dog",
    "metall", "deflate", "inflate", "huffman", "window", "block", "stream", "error",
];

/// Return `n` bytes of text made of `WORDS`, the same in every language.
fn make_text(n: usize) -> Vec<u8> {
    let mut text = Vec::with_capacity(n + 16);
    let mut x: u32 = 1;
    while text.len() < n {
        x = x.wrapping_mul(1103515245).wrapping_add(12345);
        text.extend_from_slice(WORDS[((x >> 16) & 15) as usize].as_bytes());
        text.push(b' ');
        if (x >> 24) & 7 == 0 {
            text.push(b'\n');
        }
    }
    text.truncate(n);
    text
}

fn checksum(data: &[u8]) -> u64 {
    let mut sum: u64 = 0;
    for (i, &b) in data.iter().enumerate() {
        sum = sum.wrapping_add((b as u64).wrapping_mul((i % 251 + 1) as u64));
    }
    sum
}

fn decompress(data: &[u8], limit: usize) -> Vec<u8> {
    decompress_to_vec_with_limit(data, limit).expect("bad stream")
}

fn main() {
    let args: Vec<String> = env::args().collect();
    let mode = if args.len() > 1 { args[1].as_str() } else { "compress" };
    let out = match mode {
        "compress" => {
            let text = make_text(COMPRESS_LEN);
            let packed = compress_to_vec(&text, 6);
            let d = decompress(&packed, COMPRESS_LEN);
            format!("{} {}", d.len(), checksum(&d))
        }
        "decompress" => {
            let text = make_text(DECOMPRESS_LEN);
            let packed = compress_to_vec(&text, 6);
            let mut sum: u64 = 0;
            let mut last = Vec::new();
            for _ in 0..DECOMPRESS_PASSES {
                let d = decompress(&packed, DECOMPRESS_LEN);
                sum = sum.wrapping_add(checksum(&d[..64]));
                last = d;
            }
            format!("{} {} {}", last.len(), checksum(&last), sum)
        }
        "small" => {
            let text = make_text(65536);
            let mut sum: u64 = 0;
            for i in 0..SMALL_MESSAGES {
                let start = i * 37 % (text.len() - SMALL_LEN);
                let packed = compress_to_vec(&text[start..start + SMALL_LEN], 6);
                let d = decompress(&packed, SMALL_LEN);
                sum = sum.wrapping_add(checksum(&d));
            }
            format!("{} {}", SMALL_MESSAGES, sum)
        }
        _ => {
            eprintln!("unknown mode: {}", mode);
            std::process::exit(1);
        }
    };
    println!("{}", out);
}
