use serde_json::Value;
use std::env;
use std::fmt::Write;

const ORDER_COUNT: usize = 64;
const DECODE_PASSES: usize = 6000;
const ENCODE_PASSES: usize = 6000;
const BULK_ORDER_COUNT: usize = 40000;
const BULK_PASSES: usize = 10;
const VALUE_COUNT: usize = 10000;
const NUMBERS_PASSES: usize = 2000;
const STRINGS_PASSES: usize = 300;

const NAMES: [&str; 8] = [
    "Ada", "Main Street 12", "Copenhagen", "Garden chair, oak, foldable",
    "SKU-20394-B", "Grace Hopper", "Zürich", "Warranty extension for two years",
];

/// Parts of the texts, already escaped for JSON.
const PHRASES: [&str; 8] = [
    "the quick brown fox jumps over the lazy dog", "please leave the parcel with a neighbour",
    "schöne Grüße aus Österreich", "delivered between nine and noon", "call first", "日本語",
    "the \\\"old\\\" gate", "first line\\nsecond line",
];

/// Return pseudo-random numbers from 0 to 32767, the same in every language.
struct Random {
    state: u32,
}

impl Random {
    fn next(&mut self) -> i64 {
        self.state = self.state.wrapping_mul(1103515245).wrapping_add(12345);
        ((self.state >> 16) & 0x7fff) as i64
    }

    fn name(&mut self) -> &'static str {
        NAMES[(self.next() & 7) as usize]
    }
}

fn write_order(r: &mut Random, w: &mut String) {
    let id = r.next() * r.next();
    let customer = r.name();
    let street = r.name();
    let city = r.name();
    let zip = r.next();
    write!(w, r#"{{"id":{id},"customer":"{customer}","status":"paid","note":null,"#).unwrap();
    write!(w, r#""address":{{"street":"{street}","city":"{city}","zip":{zip}}},"items":["#).unwrap();
    let item_count = 1 + r.next() % 10;
    for i in 0..item_count {
        if i > 0 {
            w.push(',');
        }
        let sku = r.name();
        let quantity = r.next() % 100;
        let price = r.next();
        let cents = 11 + r.next() % 89;
        let gift = r.next() % 2 == 1;
        write!(w, r#"{{"sku":"{sku}","quantity":{quantity},"price":{price}.{cents},"gift":{gift}}}"#).unwrap();
    }
    w.push_str("]}");
}

fn make_orders() -> Vec<String> {
    let mut r = Random { state: 1 };
    let mut orders = Vec::new();
    for _ in 0..ORDER_COUNT {
        let mut w = String::new();
        write_order(&mut r, &mut w);
        orders.push(w);
    }
    orders
}

fn decode(text: &str) -> Value {
    serde_json::from_slice(text.as_bytes()).unwrap()
}

/// Return a number that depends on some values of an order.
fn check_order(order: &Value) -> i64 {
    let id = order["id"].as_i64().unwrap();
    let customer = order["customer"].as_str().unwrap();
    let zip = order["address"]["zip"].as_i64().unwrap();
    let price = order["items"][0]["price"].as_f64().unwrap();
    id + customer.len() as i64 + zip + price as i64
}

fn main() {
    let args: Vec<String> = env::args().collect();
    let mode = if args.len() > 1 { args[1].as_str() } else { "decode" };
    let mut r = Random { state: 1 };
    let mut sum: i64 = 0;
    match mode {
        "decode" => {
            let orders = make_orders();
            for _ in 0..DECODE_PASSES {
                for text in &orders {
                    sum += check_order(&decode(text));
                }
            }
            println!("{sum}");
        }
        "encode" => {
            let orders: Vec<Value> = make_orders().iter().map(|text| decode(text)).collect();
            let mut buf = Vec::new();
            for _ in 0..ENCODE_PASSES {
                for order in &orders {
                    buf.clear();
                    serde_json::to_writer(&mut buf, order).unwrap();
                    sum += buf.len() as i64;
                }
            }
            // The names of an object have another order in every language, so this sum ignores it.
            let mut total: i64 = 0;
            for order in &orders {
                for b in serde_json::to_vec(order).unwrap() {
                    total += b as i64;
                }
            }
            println!("{sum} {total}");
        }
        "bulk" => {
            let mut w = String::from("[");
            for i in 0..BULK_ORDER_COUNT {
                if i > 0 {
                    w.push(',');
                }
                write_order(&mut r, &mut w);
            }
            w.push(']');
            for pass in 0..BULK_PASSES {
                let orders = decode(&w);
                sum += check_order(&orders[pass]);
                sum += check_order(&orders[BULK_ORDER_COUNT - 1 - pass]);
            }
            println!("{} {sum}", w.len());
        }
        "numbers" => {
            let mut w = String::from("[");
            for i in 0..VALUE_COUNT {
                if i > 0 {
                    w.push(',');
                }
                if r.next() % 2 == 1 {
                    w.push('-');
                }
                if i % 2 == 0 {
                    write!(w, "{}", r.next() * r.next()).unwrap();
                } else {
                    write!(w, "{}.{}", r.next(), r.next()).unwrap();
                }
            }
            w.push(']');
            let mut total = 0.0;
            for _ in 0..NUMBERS_PASSES {
                for number in decode(&w).as_array().unwrap() {
                    total += number.as_f64().unwrap();
                }
            }
            println!("{} {}", w.len(), total as i64);
        }
        "strings" => {
            let mut w = String::from("[");
            for i in 0..VALUE_COUNT {
                if i > 0 {
                    w.push(',');
                }
                w.push('"');
                for _ in 0..1 + r.next() % 8 {
                    w.push_str(PHRASES[(r.next() & 7) as usize]);
                    w.push_str(". ");
                }
                w.push('"');
            }
            w.push(']');
            for _ in 0..STRINGS_PASSES {
                for text in decode(&w).as_array().unwrap() {
                    let bytes = text.as_str().unwrap().as_bytes();
                    sum += bytes.len() as i64 + bytes[bytes.len() / 2] as i64;
                }
            }
            println!("{} {sum}", w.len());
        }
        _ => {
            eprintln!("unknown mode: {}", mode);
            std::process::exit(1);
        }
    }
}
