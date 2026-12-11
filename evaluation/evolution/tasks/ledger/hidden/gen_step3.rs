//! 変更依頼 3 までの公開 API だけを使ってデータディレクトリを作る（依頼 4 の移行テスト用）。
use ledger::*;

fn main() {
    let dir = std::env::args().nth(1).expect("dir");
    let mut shop = Shop::open(&dir).unwrap();
    let price = |p: &str| Money::parse_price(p).unwrap();
    let mut run = |id: &str, command: Command| {
        shop.execute(id, command).unwrap();
    };
    run("g1", Command::Receive { sku: "a".into(), qty: 10 });
    run("g2", Command::Receive { sku: "b".into(), qty: 6 });
    run("g3", Command::SetPrice { sku: "a".into(), price: price("12.34") });
    run("g4", Command::SetPrice { sku: "b".into(), price: price("0.07") });
    run("g5", Command::AddCoupon { code: "C".into(), percent: 15 });
    run("g6", Command::PlaceOrder { order_id: "o1".into(), lines: vec![("a".into(), 3), ("b".into(), 4)], coupon: Some("C".into()) });
    run("g7", Command::Reserve { reservation_id: "res1".into(), sku: "a".into(), qty: 2, expires_at: 10 });
    run("g8", Command::Reserve { reservation_id: "res2".into(), sku: "b".into(), qty: 1, expires_at: 5 });
    drop(run);
    shop.snapshot().unwrap();
    let mut run = |id: &str, command: Command| {
        shop.execute(id, command).unwrap();
    };
    run("g9", Command::AdvanceClock { now: 5 });
    run("g10", Command::ConfirmReservation { reservation_id: "res1".into(), order_id: "o2".into(), coupon: None });
    run("g11", Command::CancelLines { order_id: "o1".into(), lines: vec![("b".into(), 1)] });
    run("g12", Command::RenameSku { from: "b".into(), to: "bb".into() });
    run("g13", Command::Receive { sku: "b".into(), qty: 1 });
}
