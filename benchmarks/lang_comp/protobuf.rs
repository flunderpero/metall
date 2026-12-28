// This uses quick-protobuf. A decoded message holds views into the input.
use quick_protobuf::{BytesReader, BytesWriter, MessageRead, MessageWrite, Writer};
use std::borrow::Cow;
use std::env;

#[allow(dead_code)]
#[path = "protobuf/rust/bench.rs"]
mod bench;
use bench::{Address, Item, Order, Series, Status};

const ORDER_COUNT: usize = 64;
const ENCODE_PASSES: usize = 40000;
const DECODE_PASSES: usize = 20000;
const PACKED_LEN: usize = 1000;
const PACKED_PASSES: usize = 20000;

const NAMES: [&str; 8] = [
    "Ada", "Main Street 12", "Copenhagen", "Garden chair, oak, foldable",
    "SKU-20394-B", "Grace Hopper", "Zürich", "Warranty extension for two years",
];

/// Return pseudo-random numbers from 0 to 32767, the same in every language.
struct Random(u32);

impl Random {
    fn next(&mut self) -> i64 {
        self.0 = self.0.wrapping_mul(1103515245).wrapping_add(12345);
        ((self.0 >> 16) & 0x7fff) as i64
    }

    fn name(&mut self) -> Cow<'static, str> {
        NAMES[(self.next() & 7) as usize].into()
    }
}

fn make_order(r: &mut Random) -> Order<'static> {
    let mut o = Order::default();
    o.id = r.next() * r.next();
    o.customer = r.name();
    o.status = Status::from((r.next() % 3) as i32);
    o.address = Some(Address { street: r.name(), city: r.name(), zip: r.next() as i32 });
    let item_count = 1 + r.next() % 10;
    for _ in 0..item_count {
        o.items.push(Item {
            sku: r.name(),
            quantity: (r.next() % 100) as i32,
            price_cents: r.next() * r.next(),
            weight: r.next() as f64 / 8.0,
            gift: r.next() % 2 == 1,
        });
    }
    o.created_at = (r.next() * r.next() * r.next()) as u64;
    o.time_zone = (r.next() % 1440 - 720) as i32;
    o.signature = (0..32).map(|_| r.next() as u8).collect();
    o
}

fn make_series(r: &mut Random) -> Series<'static> {
    let mut s = Series::default();
    let (mut deltas, mut ids, mut values, mut flags) = (vec![], vec![], vec![], vec![]);
    for _ in 0..PACKED_LEN {
        deltas.push(r.next() as i32);
        ids.push((r.next() * r.next()) as u64);
        values.push(r.next() as f64 / 8.0);
        flags.push((r.next() * r.next()) as u32);
    }
    s.deltas = deltas;
    s.ids = ids;
    s.values = values.into();
    s.flags = flags.into();
    s
}

/// Encode `m` into `buf` and return the data.
fn encode<'b, M: MessageWrite>(m: &M, buf: &'b mut [u8]) -> &'b [u8] {
    let len = m.get_size();
    m.write_message(&mut Writer::new(BytesWriter::new(buf))).expect("did not fit");
    &buf[..len]
}

fn checksum(data: &[u8]) -> u64 {
    let mut sum: u64 = 0;
    for (i, &b) in data.iter().enumerate() {
        sum = sum.wrapping_add((b as u64).wrapping_mul((i % 251 + 1) as u64));
    }
    sum
}

fn main() {
    let args: Vec<String> = env::args().collect();
    let mode = if args.len() > 1 { args[1].as_str() } else { "encode" };
    let mut buf = vec![0u8; 65536];
    let mut r = Random(1);
    let mut sum: i64 = 0;
    match mode {
        "encode" => {
            let orders: Vec<Order> = (0..ORDER_COUNT).map(|_| make_order(&mut r)).collect();
            for _ in 0..ENCODE_PASSES {
                for o in &orders {
                    let data = encode(o, &mut buf);
                    sum += data.len() as i64 + data[data.len() - 1] as i64;
                }
            }
            let mut all = Vec::new();
            for o in &orders {
                all.extend_from_slice(encode(o, &mut buf));
            }
            println!("{} {}", sum, checksum(&all));
        }
        "decode" => {
            let messages: Vec<Vec<u8>> =
                (0..ORDER_COUNT).map(|_| encode(&make_order(&mut r), &mut buf).to_vec()).collect();
            for _ in 0..DECODE_PASSES {
                for data in &messages {
                    let o = Order::from_reader(&mut BytesReader::from_bytes(data), data)
                        .expect("bad message");
                    let last = &o.items[o.items.len() - 1];
                    sum += o.id + o.customer.len() as i64;
                    sum += o.address.as_ref().expect("no address").zip as i64;
                    sum += o.items.len() as i64 + last.price_cents + o.signature[31] as i64;
                }
            }
            println!("{}", sum);
        }
        "packed" => {
            let s = make_series(&mut r);
            let mut check = 0;
            for p in 0..PACKED_PASSES {
                let data = encode(&s, &mut buf);
                let d = Series::from_reader(&mut BytesReader::from_bytes(data), data)
                    .expect("bad message");
                let last = d.ids.len() - 1;
                sum += data.len() as i64 + d.deltas[last] as i64 + d.ids[last] as i64;
                sum += d.values[last] as i64 + d.flags[last] as i64;
                if p == PACKED_PASSES - 1 {
                    check = checksum(data);
                }
            }
            println!("{} {}", sum, check);
        }
        _ => {
            eprintln!("unknown mode: {}", mode);
            std::process::exit(1);
        }
    }
}
