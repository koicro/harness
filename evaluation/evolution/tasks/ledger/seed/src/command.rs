//! コマンドと結果。どちらもログに書かれる。

use serde::{Deserialize, Serialize};

use crate::money::Money;

/// 状態を変える依頼。`Shop::execute` に渡す。
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "type")]
pub enum Command {
    /// 在庫を受け入れる。
    Receive { sku: String, qty: u32 },
    /// 単価を設定する。設定していない SKU の単価は 0。
    SetPrice { sku: String, price: Money },
    /// クーポンを登録する（同じコードは上書き）。
    AddCoupon { code: String, percent: u8 },
    /// 注文を受け付け、在庫を引き当てる。全明細を引き当てられるときだけ受け付ける。
    PlaceOrder {
        order_id: String,
        lines: Vec<(String, u32)>,
        coupon: Option<String>,
    },
    /// 注文を取り消し、在庫を戻して全額を返金する。
    CancelOrder { order_id: String },
}

/// コマンドの結果。冪等な再実行では、記録した結果をそのまま返す。
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "type")]
pub enum Outcome {
    Done,
    OrderPlaced { total: Money },
    OrderCancelled { refund: Money },
}
