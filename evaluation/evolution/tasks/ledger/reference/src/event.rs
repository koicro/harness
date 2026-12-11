use serde::{Deserialize, Serialize};
use serde_json::Value;

use crate::command::{Command, Outcome};
use crate::error::Error;
use crate::money::Money;

pub(crate) const FORMAT_VERSION: u64 = if cfg!(feature = "level4") { 2 } else { 1 };

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "type")]
pub(crate) enum Event {
    StockReceived { sku: String, qty: u32 },
    PriceSet { sku: String, price: Money },
    CouponAdded { code: String, percent: u8 },
    OrderPlaced { order_id: String, lines: Vec<(String, u32)>, unit_prices: Vec<Money>, percent: u8, total: Money },
    OrderCancelled { order_id: String, refund: Money },
    Reserved { reservation_id: String, sku: String, qty: u32, expires_at: u64 },
    Released { reservation_id: String },
    ReservationConfirmed { reservation_id: String, order_id: String, unit_price: Money, percent: u8, total: Money },
    ClockAdvanced { now: u64, expired: Vec<String> },
    LinesCancelled { order_id: String, lines: Vec<(String, u32)>, refund: Money, total: Money },
    SkuRenamed { from: String, to: String },
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub(crate) struct Batch {
    pub v: u64,
    pub seq: u64,
    pub request_id: String,
    pub command: Command,
    pub outcome: Outcome,
    pub events: Vec<Event>,
}

pub(crate) fn upcast(mut value: Value) -> Result<Value, Error> {
    match value.get("v").and_then(Value::as_u64) {
        Some(v) if v == FORMAT_VERSION => Ok(value),
        // 版 1 → 2: 金額の表し方だけが違い、Money はどちらも読める。
        Some(1) if FORMAT_VERSION == 2 => {
            value["v"] = Value::from(2);
            Ok(value)
        }
        Some(other) => Err(Error::Corrupt(format!("未対応の形式の版です: {other}"))),
        None => Err(Error::Corrupt("形式の版がありません".to_string())),
    }
}
