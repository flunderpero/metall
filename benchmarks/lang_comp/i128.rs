use std::env;

// 128-bit integer throughput. Each loop feeds the accumulator back into the
// next operand so the chain cannot be closed-formed or hoisted away.
fn main() {
    let mode = env::args().nth(1).unwrap_or_else(|| "add".to_string());
    const ADD_N: u64 = 500_000_000;
    const MUL_N: u64 = 300_000_000;
    const DIV_N: u64 = 5_000_000;
    let acc: u128 = match mode.as_str() {
        "add" => {
            let mut acc: u128 = 0;
            for i in 0..ADD_N {
                let v = ((acc as u64) ^ i) as u128;
                acc = acc.wrapping_add((v << 64) | v);
            }
            acc
        }
        "mul" => {
            let mut acc: u128 = 1;
            for i in 0..MUL_N {
                let v = ((acc as u64) ^ i) as u128;
                acc = acc.wrapping_mul(v | 1);
            }
            acc
        }
        "div" => {
            let big: u128 = u128::MAX;
            let mut acc: u128 = 0;
            for i in 0..DIV_N {
                let v = ((acc as u64) ^ i) as u128;
                acc = acc.wrapping_add(big / (v | 1));
            }
            acc
        }
        _ => {
            eprintln!("unknown mode: {}", mode);
            std::process::exit(1);
        }
    };
    println!("{}:{}", (acc >> 64) as u64, acc as u64);
}
