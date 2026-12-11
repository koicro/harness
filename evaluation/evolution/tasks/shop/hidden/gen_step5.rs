//! 変更依頼 5 までの公開 API だけを使ってデータファイルを作る。
use shop::*;

fn main() {
    let path = std::env::args().nth(1).expect("path");
    let mut s = Shop::open(&path).unwrap();
    s.add_warehouse("east").unwrap();
    s.add_stock("a", 5).unwrap();
    s.add_stock_to("east", "a", 3).unwrap();
    s.add_stock("b", 2).unwrap();
    s.place_order("o1", &[("a", 6)]).unwrap();
}
