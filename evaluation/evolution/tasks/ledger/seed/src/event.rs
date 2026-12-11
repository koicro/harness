//! イベントと、1コマンド分のイベントをまとめた `Batch`。ログの1行が1つの `Batch`。

use serde::{Deserialize, Serialize};
use serde_json::Value;

use crate::command::{Command, Outcome};
use crate::error::Error;
use crate::money::Money;

/// いま書く形式の版。
pub(crate) const FORMAT_VERSION: u64 = 1;

/// 起きたこと。書いた後は変更しない（ARCHITECTURE.md の不変条件 6）。
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "type")]
pub(crate) enum Event {
    StockReceived {
        sku: String,
        qty: u32,
    },
    PriceSet {
        sku: String,
        price: Money,
    },
    CouponAdded {
        code: String,
        percent: u8,
    },
    /// 受け付けた時点の単価と割引率、請求額を記録する。後で単価が変わっても注文は変わらない。
    OrderPlaced {
        order_id: String,
        lines: Vec<(String, u32)>,
        unit_prices: Vec<Money>,
        percent: u8,
        total: Money,
    },
    OrderCancelled {
        order_id: String,
        refund: Money,
    },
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

/// 読み込んだ行（またはスナップショット）を、いまの形式に直す。
/// 形式を変えたら、ここに古い版からの変換を加える。未知の版は読まない。
pub(crate) fn upcast(value: Value) -> Result<Value, Error> {
    match value.get("v").and_then(Value::as_u64) {
        Some(FORMAT_VERSION) => Ok(value),
        Some(other) => Err(Error::Corrupt(format!("未対応の形式の版です: {other}"))),
        None => Err(Error::Corrupt("形式の版がありません".to_string())),
    }
}
