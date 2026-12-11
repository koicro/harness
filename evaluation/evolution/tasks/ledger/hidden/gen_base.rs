//! 種（seed）の版でデータディレクトリを作る。出力は hidden/data/base に固定して置く。
//! 作り直すとき: 種のクレートの examples/ に写して `cargo run --example gen_base -- <dir>`。
use ledger::*;

fn main() {
    let dir = std::env::args().nth(1).expect("dir");
    let mut shop = Shop::open(&dir).unwrap();
    let price = |p: &str| Money::parse_price(p).unwrap();
    shop.execute("r1", Command::Receive { sku: "a".into(), qty: 10 }).unwrap();
    shop.execute("r2", Command::Receive { sku: "b".into(), qty: 5 }).unwrap();
    shop.execute("p1", Command::SetPrice { sku: "a".into(), price: price("100") }).unwrap();
    shop.execute("p2", Command::SetPrice { sku: "b".into(), price: price("0.5") }).unwrap();
    shop.execute("c1", Command::AddCoupon { code: "OFF10".into(), percent: 10 }).unwrap();
    shop.execute("o1", Command::PlaceOrder { order_id: "o1".into(), lines: vec![("a".into(), 3), ("b".into(), 2)], coupon: Some("OFF10".into()) }).unwrap();
    shop.snapshot().unwrap();
    shop.execute("o2", Command::PlaceOrder { order_id: "o2".into(), lines: vec![("a".into(), 1)], coupon: None }).unwrap();
    shop.execute("x1", Command::CancelOrder { order_id: "o1".into() }).unwrap();
}
