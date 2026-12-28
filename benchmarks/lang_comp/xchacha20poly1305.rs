use chacha20poly1305::aead::{AeadInOut, KeyInit};
use chacha20poly1305::{Key, XChaCha20Poly1305, XNonce};
use std::env;

const BULK_LEN: usize = 256 * 1024 * 1024;
const SMALL_MESSAGES: usize = 1000000;
const SMALL_LEN: usize = 64;

fn hex(bytes: &[u8]) -> String {
    bytes.iter().map(|b| format!("{:02x}", b)).collect()
}

fn main() {
    let args: Vec<String> = env::args().collect();
    let mode = if args.len() > 1 { args[1].as_str() } else { "bulk" };

    let mut key = [0u8; 32];
    for (i, b) in key.iter_mut().enumerate() {
        *b = i as u8;
    }
    let c = XChaCha20Poly1305::new(&Key::from(key));
    let mut nonce = [0u8; 24];
    for (i, b) in nonce.iter_mut().enumerate() {
        *b = (0x40 + i) as u8;
    }
    let aad = b"xchacha20poly1305";

    let out = match mode {
        "bulk" => {
            let mut data = vec![0u8; BULK_LEN + 16];
            for i in 0..BULK_LEN {
                data[i] = (i % 256) as u8;
            }
            let tag = c
                .encrypt_inout_detached(&XNonce::from(nonce), aad, (&mut data[..BULK_LEN]).into())
                .unwrap();
            data[BULK_LEN..].copy_from_slice(&tag);
            hex(&data[BULK_LEN..])
        }
        "small" => {
            let mut buf = [0u8; SMALL_LEN + 16];
            let mut acc = [0u8; 16];
            for i in 0..SMALL_MESSAGES {
                for j in 0..8 {
                    let b = ((i >> (8 * j)) & 0xff) as u8;
                    nonce[j] = b;
                    buf[j] = b;
                }
                for j in 8..SMALL_LEN {
                    buf[j] = 0;
                }
                let tag = c
                    .encrypt_inout_detached(&XNonce::from(nonce), aad, (&mut buf[..SMALL_LEN]).into())
                    .unwrap();
                buf[SMALL_LEN..].copy_from_slice(&tag);
                for j in 0..16 {
                    acc[j] ^= buf[SMALL_LEN + j];
                }
            }
            hex(&acc)
        }
        "open" => {
            let mut data = vec![0u8; BULK_LEN + 16];
            for i in 0..BULK_LEN {
                data[i] = (i % 256) as u8;
            }
            let n = XNonce::from(nonce);
            let tag = c.encrypt_inout_detached(&n, aad, (&mut data[..BULK_LEN]).into()).unwrap();
            data[BULK_LEN..].copy_from_slice(&tag);
            let tag_hex = hex(&data[BULK_LEN..]);
            c.decrypt_inout_detached(&n, aad, (&mut data[..BULK_LEN]).into(), &tag)
                .expect("bad tag");
            format!("{} {}", tag_hex, hex(&data[BULK_LEN - 16..BULK_LEN]))
        }
        _ => {
            eprintln!("unknown mode: {}", mode);
            std::process::exit(1);
        }
    };
    println!("{}", out);
}
