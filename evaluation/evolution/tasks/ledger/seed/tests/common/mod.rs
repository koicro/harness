#![allow(dead_code)]

use std::path::PathBuf;

use ledger::{Command, Money, Shop};

/// テストごとの空のディレクトリ。
pub fn temp_dir(name: &str) -> PathBuf {
    let dir = std::env::temp_dir().join(format!("ledger-test-{}-{name}", std::process::id()));
    let _ = std::fs::remove_dir_all(&dir);
    dir
}

pub fn receive(sku: &str, qty: u32) -> Command {
    Command::Receive {
        sku: sku.into(),
        qty,
    }
}

pub fn set_price(sku: &str, price: &str) -> Command {
    Command::SetPrice {
        sku: sku.into(),
        price: Money::parse_price(price).unwrap(),
    }
}

pub fn coupon(code: &str, percent: u8) -> Command {
    Command::AddCoupon {
        code: code.into(),
        percent,
    }
}

pub fn place(order_id: &str, lines: &[(&str, u32)], coupon: Option<&str>) -> Command {
    Command::PlaceOrder {
        order_id: order_id.into(),
        lines: lines
            .iter()
            .map(|(sku, qty)| (sku.to_string(), *qty))
            .collect(),
        coupon: coupon.map(str::to_string),
    }
}

pub fn cancel(order_id: &str) -> Command {
    Command::CancelOrder {
        order_id: order_id.into(),
    }
}

pub fn yen(text: &str) -> Money {
    Money::parse_price(text).unwrap()
}

/// 開き直して再生した状態が、動いている状態と一致することを確かめる。
pub fn assert_replays(shop: &Shop, dir: &PathBuf) {
    let reopened = Shop::open(dir).unwrap();
    assert_eq!(
        reopened.state_digest(),
        shop.state_digest(),
        "再生した状態が一致しません"
    );
}
