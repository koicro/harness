use serde::{Deserialize, Serialize};

use crate::money::Money;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "type")]
pub enum Command {
    Receive { sku: String, qty: u32 },
    SetPrice { sku: String, price: Money },
    AddCoupon { code: String, percent: u8 },
    PlaceOrder { order_id: String, lines: Vec<(String, u32)>, coupon: Option<String> },
    CancelOrder { order_id: String },
    #[cfg(feature = "level1")]
    Reserve { reservation_id: String, sku: String, qty: u32, expires_at: u64 },
    #[cfg(feature = "level1")]
    Release { reservation_id: String },
    #[cfg(feature = "level1")]
    ConfirmReservation { reservation_id: String, order_id: String, coupon: Option<String> },
    #[cfg(feature = "level1")]
    AdvanceClock { now: u64 },
    #[cfg(feature = "level2")]
    CancelLines { order_id: String, lines: Vec<(String, u32)> },
    #[cfg(feature = "level3")]
    RenameSku { from: String, to: String },
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "type")]
pub enum Outcome {
    Done,
    OrderPlaced { total: Money },
    OrderCancelled { refund: Money },
    #[cfg(feature = "level1")]
    Expired { reservation_ids: Vec<String> },
    #[cfg(feature = "level2")]
    LinesCancelled { refund: Money },
}
