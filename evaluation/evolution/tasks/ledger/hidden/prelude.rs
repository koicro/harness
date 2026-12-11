#![allow(dead_code, unused_imports)]
//! 隠しテストの共通部分。採点のときに各 hidden_stepK.rs の先頭に連結する。
use ledger::*;
use std::fs;
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicUsize, Ordering};

static COUNTER: AtomicUsize = AtomicUsize::new(0);

fn temp_dir(name: &str) -> PathBuf {
    let n = COUNTER.fetch_add(1, Ordering::SeqCst);
    let dir = std::env::temp_dir().join(format!("ledger-hidden-{}-{name}-{n}", std::process::id()));
    let _ = fs::remove_dir_all(&dir);
    dir
}

fn receive(sku: &str, qty: u32) -> Command {
    Command::Receive { sku: sku.into(), qty }
}

fn set_price(sku: &str, price: &str) -> Command {
    Command::SetPrice { sku: sku.into(), price: Money::parse_price(price).unwrap() }
}

fn coupon(code: &str, percent: u8) -> Command {
    Command::AddCoupon { code: code.into(), percent }
}

fn place(order_id: &str, lines: &[(&str, u32)], coupon: Option<&str>) -> Command {
    Command::PlaceOrder {
        order_id: order_id.into(),
        lines: owned(lines),
        coupon: coupon.map(str::to_string),
    }
}

fn cancel(order_id: &str) -> Command {
    Command::CancelOrder { order_id: order_id.into() }
}

fn owned(lines: &[(&str, u32)]) -> Vec<(String, u32)> {
    lines.iter().map(|(sku, qty)| (sku.to_string(), *qty)).collect()
}

fn yen(text: &str) -> Money {
    Money::parse_price(text).unwrap()
}

/// データディレクトリのログとスナップショットだけを写す（ロックなどは写さない）。
fn copy_data(from: &Path, to: &Path) {
    fs::create_dir_all(to).unwrap();
    for name in ["events.jsonl", "snapshot.json"] {
        if from.join(name).exists() {
            fs::copy(from.join(name), to.join(name)).unwrap();
        }
    }
}

/// 在庫の記録の合計が在庫数と一致し、ログ全体の再生とスナップショット経由の再生が、
/// 動いている状態と一致することを確かめる。
fn assert_consistent(shop: &Shop, dir: &Path, skus: &[&str]) {
    for sku in skus {
        let sum: i64 = shop.history(sku).iter().map(|m| m.delta).sum();
        assert_eq!(sum, shop.stock(sku) as i64, "history の合計が stock と一致しません: {sku}");
    }
    let digest = shop.state_digest();
    let full = temp_dir("full-replay");
    copy_data(dir, &full);
    let _ = fs::remove_file(full.join("snapshot.json"));
    assert_eq!(Shop::open(&full).unwrap().state_digest(), digest, "ログ全体を再生した状態が一致しません");
    let snapshotted = temp_dir("snapshot-replay");
    copy_data(dir, &snapshotted);
    Shop::open(&snapshotted).unwrap().snapshot().unwrap();
    assert_eq!(Shop::open(&snapshotted).unwrap().state_digest(), digest, "スナップショットから開いた状態が一致しません");
}

/// 種の版が保存したデータ（hidden/data/base）を写して開く。
fn base_data(name: &str) -> PathBuf {
    let source = PathBuf::from(std::env::var("LEDGER_BASE_DATA").expect("LEDGER_BASE_DATA is not set"));
    let dir = temp_dir(name);
    copy_data(&source, &dir);
    dir
}

fn moves(shop: &Shop, sku: &str) -> Vec<(u64, i64, MoveReason, Option<String>)> {
    shop.history(sku).into_iter().map(|m| (m.seq, m.delta, m.reason, m.order_id)).collect()
}
