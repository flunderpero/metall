use base64::engine::general_purpose::STANDARD;
use base64::Engine;
use std::env;

const BULK_LEN: usize = 24 * 1024 * 1024;
const BULK_PASSES: usize = 32;
const SMALL_MESSAGES: usize = 16000000;
const ALPHABET: &[u8] = b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";

fn hex(bytes: &[u8]) -> String {
    bytes.iter().map(|b| format!("{:02x}", b)).collect()
}

fn main() {
    let args: Vec<String> = env::args().collect();
    let mode = if args.len() > 1 { args[1].as_str() } else { "encode" };

    let out = match mode {
        "encode" => {
            let mut data = vec![0u8; BULK_LEN];
            for i in 0..BULK_LEN {
                data[i] = (i % 256) as u8;
            }
            let mut encoded = vec![0u8; BULK_LEN / 3 * 4];
            for pass in 0..BULK_PASSES {
                data[pass] = pass as u8;
                STANDARD.encode_slice(&data, &mut encoded).unwrap();
            }
            String::from_utf8(encoded[..44].to_vec()).unwrap()
        }
        "decode" => {
            let chars = BULK_LEN / 3 * 4;
            let mut text = vec![0u8; chars];
            for i in 0..chars {
                text[i] = ALPHABET[i % 64];
            }
            let mut decoded = vec![0u8; BULK_LEN + 16];
            for pass in 0..BULK_PASSES {
                text[pass] = ALPHABET[pass * 7 % 64];
                STANDARD.decode_slice(&text, &mut decoded).unwrap();
            }
            hex(&decoded[..32])
        }
        "small" => {
            let mut msg = [0u8; 32];
            let mut encoded = [0u8; 48];
            let mut decoded = [0u8; 48];
            let mut acc = [0u8; 32];
            for i in 0..SMALL_MESSAGES {
                for j in 0..8 {
                    msg[j] = ((i >> (8 * j)) & 255) as u8;
                }
                let e = STANDARD.encode_slice(&msg, &mut encoded).unwrap();
                let d = STANDARD.decode_slice(&encoded[..e], &mut decoded).unwrap();
                for j in 0..d {
                    let k = (i + j) & 31;
                    acc[k] = acc[k].wrapping_add(decoded[j]);
                }
            }
            hex(&acc)
        }
        _ => {
            eprintln!("unknown mode: {}", mode);
            std::process::exit(1);
        }
    };
    println!("{}", out);
}
