// Automatically generated rust module for 'bench.proto' file

#![allow(non_snake_case)]
#![allow(non_upper_case_globals)]
#![allow(non_camel_case_types)]
#![allow(unused_imports)]
#![allow(unknown_lints)]
#![allow(clippy::all)]
#![cfg_attr(rustfmt, rustfmt_skip)]


use std::borrow::Cow;
use quick_protobuf::{MessageInfo, MessageRead, MessageWrite, BytesReader, Writer, WriterBackend, Result};
use quick_protobuf::sizeofs::*;
use super::*;

#[derive(Debug, PartialEq, Eq, Clone, Copy)]
pub enum Status {
    STATUS_UNSPECIFIED = 0,
    STATUS_OPEN = 1,
    STATUS_SHIPPED = 2,
}

impl Default for Status {
    fn default() -> Self {
        Status::STATUS_UNSPECIFIED
    }
}

impl From<i32> for Status {
    fn from(i: i32) -> Self {
        match i {
            0 => Status::STATUS_UNSPECIFIED,
            1 => Status::STATUS_OPEN,
            2 => Status::STATUS_SHIPPED,
            _ => Self::default(),
        }
    }
}

impl<'a> From<&'a str> for Status {
    fn from(s: &'a str) -> Self {
        match s {
            "STATUS_UNSPECIFIED" => Status::STATUS_UNSPECIFIED,
            "STATUS_OPEN" => Status::STATUS_OPEN,
            "STATUS_SHIPPED" => Status::STATUS_SHIPPED,
            _ => Self::default(),
        }
    }
}

#[allow(clippy::derive_partial_eq_without_eq)]
#[derive(Debug, Default, PartialEq, Clone)]
pub struct Address<'a> {
    pub street: Cow<'a, str>,
    pub city: Cow<'a, str>,
    pub zip: i32,
}

impl<'a> MessageRead<'a> for Address<'a> {
    fn from_reader(r: &mut BytesReader, bytes: &'a [u8]) -> Result<Self> {
        let mut msg = Self::default();
        while !r.is_eof() {
            match r.next_tag(bytes) {
                Ok(10) => msg.street = r.read_string(bytes).map(Cow::Borrowed)?,
                Ok(18) => msg.city = r.read_string(bytes).map(Cow::Borrowed)?,
                Ok(24) => msg.zip = r.read_int32(bytes)?,
                Ok(t) => { r.read_unknown(bytes, t)?; }
                Err(e) => return Err(e),
            }
        }
        Ok(msg)
    }
}

impl<'a> MessageWrite for Address<'a> {
    fn get_size(&self) -> usize {
        0
        + if self.street == "" { 0 } else { 1 + sizeof_len((&self.street).len()) }
        + if self.city == "" { 0 } else { 1 + sizeof_len((&self.city).len()) }
        + if self.zip == 0i32 { 0 } else { 1 + sizeof_varint(*(&self.zip) as u64) }
    }

    fn write_message<W: WriterBackend>(&self, w: &mut Writer<W>) -> Result<()> {
        if self.street != "" { w.write_with_tag(10, |w| w.write_string(&**&self.street))?; }
        if self.city != "" { w.write_with_tag(18, |w| w.write_string(&**&self.city))?; }
        if self.zip != 0i32 { w.write_with_tag(24, |w| w.write_int32(*&self.zip))?; }
        Ok(())
    }
}

#[allow(clippy::derive_partial_eq_without_eq)]
#[derive(Debug, Default, PartialEq, Clone)]
pub struct Item<'a> {
    pub sku: Cow<'a, str>,
    pub quantity: i32,
    pub price_cents: i64,
    pub weight: f64,
    pub gift: bool,
}

impl<'a> MessageRead<'a> for Item<'a> {
    fn from_reader(r: &mut BytesReader, bytes: &'a [u8]) -> Result<Self> {
        let mut msg = Self::default();
        while !r.is_eof() {
            match r.next_tag(bytes) {
                Ok(10) => msg.sku = r.read_string(bytes).map(Cow::Borrowed)?,
                Ok(16) => msg.quantity = r.read_int32(bytes)?,
                Ok(24) => msg.price_cents = r.read_int64(bytes)?,
                Ok(33) => msg.weight = r.read_double(bytes)?,
                Ok(40) => msg.gift = r.read_bool(bytes)?,
                Ok(t) => { r.read_unknown(bytes, t)?; }
                Err(e) => return Err(e),
            }
        }
        Ok(msg)
    }
}

impl<'a> MessageWrite for Item<'a> {
    fn get_size(&self) -> usize {
        0
        + if self.sku == "" { 0 } else { 1 + sizeof_len((&self.sku).len()) }
        + if self.quantity == 0i32 { 0 } else { 1 + sizeof_varint(*(&self.quantity) as u64) }
        + if self.price_cents == 0i64 { 0 } else { 1 + sizeof_varint(*(&self.price_cents) as u64) }
        + if self.weight == 0f64 { 0 } else { 1 + 8 }
        + if self.gift == false { 0 } else { 1 + sizeof_varint(*(&self.gift) as u64) }
    }

    fn write_message<W: WriterBackend>(&self, w: &mut Writer<W>) -> Result<()> {
        if self.sku != "" { w.write_with_tag(10, |w| w.write_string(&**&self.sku))?; }
        if self.quantity != 0i32 { w.write_with_tag(16, |w| w.write_int32(*&self.quantity))?; }
        if self.price_cents != 0i64 { w.write_with_tag(24, |w| w.write_int64(*&self.price_cents))?; }
        if self.weight != 0f64 { w.write_with_tag(33, |w| w.write_double(*&self.weight))?; }
        if self.gift != false { w.write_with_tag(40, |w| w.write_bool(*&self.gift))?; }
        Ok(())
    }
}

#[allow(clippy::derive_partial_eq_without_eq)]
#[derive(Debug, Default, PartialEq, Clone)]
pub struct Order<'a> {
    pub id: i64,
    pub customer: Cow<'a, str>,
    pub status: Status,
    pub address: Option<Address<'a>>,
    pub items: Vec<Item<'a>>,
    pub created_at: u64,
    pub time_zone: i32,
    pub signature: Cow<'a, [u8]>,
}

impl<'a> MessageRead<'a> for Order<'a> {
    fn from_reader(r: &mut BytesReader, bytes: &'a [u8]) -> Result<Self> {
        let mut msg = Self::default();
        while !r.is_eof() {
            match r.next_tag(bytes) {
                Ok(8) => msg.id = r.read_int64(bytes)?,
                Ok(18) => msg.customer = r.read_string(bytes).map(Cow::Borrowed)?,
                Ok(24) => msg.status = r.read_enum(bytes)?,
                Ok(34) => msg.address = Some(r.read_message::<Address>(bytes)?),
                Ok(42) => msg.items.push(r.read_message::<Item>(bytes)?),
                Ok(49) => msg.created_at = r.read_fixed64(bytes)?,
                Ok(56) => msg.time_zone = r.read_sint32(bytes)?,
                Ok(66) => msg.signature = r.read_bytes(bytes).map(Cow::Borrowed)?,
                Ok(t) => { r.read_unknown(bytes, t)?; }
                Err(e) => return Err(e),
            }
        }
        Ok(msg)
    }
}

impl<'a> MessageWrite for Order<'a> {
    fn get_size(&self) -> usize {
        0
        + if self.id == 0i64 { 0 } else { 1 + sizeof_varint(*(&self.id) as u64) }
        + if self.customer == "" { 0 } else { 1 + sizeof_len((&self.customer).len()) }
        + if self.status == bench::Status::STATUS_UNSPECIFIED { 0 } else { 1 + sizeof_varint(*(&self.status) as u64) }
        + self.address.as_ref().map_or(0, |m| 1 + sizeof_len((m).get_size()))
        + self.items.iter().map(|s| 1 + sizeof_len((s).get_size())).sum::<usize>()
        + if self.created_at == 0u64 { 0 } else { 1 + 8 }
        + if self.time_zone == 0i32 { 0 } else { 1 + sizeof_sint32(*(&self.time_zone)) }
        + if self.signature == Cow::Borrowed(b"") { 0 } else { 1 + sizeof_len((&self.signature).len()) }
    }

    fn write_message<W: WriterBackend>(&self, w: &mut Writer<W>) -> Result<()> {
        if self.id != 0i64 { w.write_with_tag(8, |w| w.write_int64(*&self.id))?; }
        if self.customer != "" { w.write_with_tag(18, |w| w.write_string(&**&self.customer))?; }
        if self.status != bench::Status::STATUS_UNSPECIFIED { w.write_with_tag(24, |w| w.write_enum(*&self.status as i32))?; }
        if let Some(ref s) = self.address { w.write_with_tag(34, |w| w.write_message(s))?; }
        for s in &self.items { w.write_with_tag(42, |w| w.write_message(s))?; }
        if self.created_at != 0u64 { w.write_with_tag(49, |w| w.write_fixed64(*&self.created_at))?; }
        if self.time_zone != 0i32 { w.write_with_tag(56, |w| w.write_sint32(*&self.time_zone))?; }
        if self.signature != Cow::Borrowed(b"") { w.write_with_tag(66, |w| w.write_bytes(&**&self.signature))?; }
        Ok(())
    }
}

#[allow(clippy::derive_partial_eq_without_eq)]
#[derive(Debug, Default, PartialEq, Clone)]
pub struct Series<'a> {
    pub deltas: Vec<i32>,
    pub ids: Vec<u64>,
    pub values: Cow<'a, [f64]>,
    pub flags: Cow<'a, [u32]>,
}

impl<'a> MessageRead<'a> for Series<'a> {
    fn from_reader(r: &mut BytesReader, bytes: &'a [u8]) -> Result<Self> {
        let mut msg = Self::default();
        while !r.is_eof() {
            match r.next_tag(bytes) {
                Ok(10) => msg.deltas = r.read_packed(bytes, |r, bytes| Ok(r.read_int32(bytes)?))?,
                Ok(18) => msg.ids = r.read_packed(bytes, |r, bytes| Ok(r.read_uint64(bytes)?))?,
                Ok(26) => msg.values = r.read_packed_fixed(bytes)?.into(),
                Ok(34) => msg.flags = r.read_packed_fixed(bytes)?.into(),
                Ok(t) => { r.read_unknown(bytes, t)?; }
                Err(e) => return Err(e),
            }
        }
        Ok(msg)
    }
}

impl<'a> MessageWrite for Series<'a> {
    fn get_size(&self) -> usize {
        0
        + if self.deltas.is_empty() { 0 } else { 1 + sizeof_len(self.deltas.iter().map(|s| sizeof_varint(*(s) as u64)).sum::<usize>()) }
        + if self.ids.is_empty() { 0 } else { 1 + sizeof_len(self.ids.iter().map(|s| sizeof_varint(*(s) as u64)).sum::<usize>()) }
        + if self.values.is_empty() { 0 } else { 1 + sizeof_len(self.values.len() * 8) }
        + if self.flags.is_empty() { 0 } else { 1 + sizeof_len(self.flags.len() * 4) }
    }

    fn write_message<W: WriterBackend>(&self, w: &mut Writer<W>) -> Result<()> {
        w.write_packed_with_tag(10, &self.deltas, |w, m| w.write_int32(*m), &|m| sizeof_varint(*(m) as u64))?;
        w.write_packed_with_tag(18, &self.ids, |w, m| w.write_uint64(*m), &|m| sizeof_varint(*(m) as u64))?;
        w.write_packed_fixed_with_tag(26, &self.values)?;
        w.write_packed_fixed_with_tag(34, &self.flags)?;
        Ok(())
    }
}

