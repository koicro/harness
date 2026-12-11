//! 変更依頼 4 までの公開 API だけを使ってデータファイルを作る。
use shop::*;

fn main() {
    let path = std::env::args().nth(1).expect("path");
    let mut s = Shop::open(&path).unwrap();
    s.set_price("a", "100").unwrap();
    s.set_price("b", "0.5").unwrap();
    s.add_coupon("OFF10", 10).unwrap();
    s.add_stock("a", 10).unwrap();
    s.add_stock("b", 4).unwrap();
    s.place_order_with("o1", &[("a", 3), ("b", 2)], &OrderOptions { coupon: Some("OFF10".into()), ..Default::default() }).unwrap();
    s.place_order("o2", &[("a", 2)]).unwrap();
    s.cancel_lines("o2", &[("a", 1)]).unwrap();
    s.place_order_with("o3", &[("b", 5)], &OrderOptions { allow_backorder: true, ..Default::default() }).unwrap();
    s.place_order("o4", &[("a", 1)]).unwrap();
    s.cancel_order("o4").unwrap();
}
