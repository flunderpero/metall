use std::collections::HashMap;
use std::env;

fn hash(mut x: u64) -> u64 {
    x ^= x >> 30;
    x = x.wrapping_mul(0xbf58476d1ce4e5b9);
    x ^= x >> 27;
    x = x.wrapping_mul(0x94d049bb133111eb);
    x ^= x >> 31;
    x
}

// The key with the number `i`. It is never 0, and no two keys are the same.
fn key(i: u64) -> u64 {
    hash(i + 1)
}

fn n() -> u64 {
    // Read N opaquely so the optimizer cannot precompute the whole run.
    env::var("MAP_N").ok().and_then(|s| s.parse().ok()).unwrap_or(1_000_000)
}

fn build(n: u64) -> HashMap<u64, u64> {
    let mut m = HashMap::new();
    for i in 0..n {
        m.insert(key(i), i);
    }
    m
}

fn hits(n: u64, ops: u64) -> u64 {
    let m = build(n);
    let mut acc: u64 = 0;
    for i in 0..ops {
        acc = acc.wrapping_add(m[&key(hash(i) % n)]);
    }
    acc
}

fn main() {
    let mode = env::args().nth(1).unwrap_or_else(|| "grow".to_string());
    let n = n();
    let mut acc: u64 = 0;

    match mode.as_str() {
        "grow" => {
            let rounds = 20;
            for r in 0..rounds {
                let m = build(n);
                acc = acc.wrapping_add(m[&key(r)]);
            }
        }
        "hit" => acc = hits(n, n * 50),
        "small" => acc = hits(n / 1000, n * 200),
        "miss" => {
            let ops = n * 50;
            let m = build(n);
            for i in 0..ops {
                acc += m.contains_key(&key(n + hash(i) % n)) as u64;
            }
        }
        "churn" => {
            let ops = n * 10;
            let mut m = build(n);
            for i in 0..ops {
                acc += m.remove(&key(i)).is_some() as u64;
                m.insert(key(i + n), i);
            }
            acc += m.len() as u64;
        }
        "iter" => {
            let passes = 500;
            let m = build(n);
            for _ in 0..passes {
                for v in m.values() {
                    acc = acc.wrapping_add(*v);
                }
            }
        }
        "str" => {
            let len = n / 10;
            let ops = n * 20;
            let keys: Vec<String> = (0..len).map(|i| format!("key-{}", i)).collect();
            let mut m: HashMap<&str, u64> = HashMap::new();
            for (i, k) in keys.iter().enumerate() {
                m.insert(k, i as u64);
            }
            for i in 0..ops {
                acc = acc.wrapping_add(m[keys[(hash(i) % len) as usize].as_str()]);
            }
        }
        other => {
            eprintln!("Unknown mode: {}", other);
            std::process::exit(1);
        }
    }
    println!("{}: {}", mode, acc);
}
