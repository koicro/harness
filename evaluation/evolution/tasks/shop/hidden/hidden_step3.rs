use shop::*;
use std::path::PathBuf;

fn temp_path(name: &str) -> PathBuf {
    let dir = std::env::temp_dir().join(format!("shop-hidden-{}-{}", std::process::id(), name));
    let _ = std::fs::remove_dir_all(&dir);
    std::fs::create_dir_all(&dir).unwrap();
    dir.join("data.json")
}

#[allow(dead_code)]
fn lines(items: &[(&str, u32)]) -> Vec<(String, u32)> {
    items.iter().map(|(k, q)| (k.to_string(), *q)).collect()
}

fn setup(name: &str) -> Shop {
    let mut s = Shop::open(temp_path(name)).unwrap();
    s.set_price("a", "100").unwrap();
    s.set_price("b", "0.5").unwrap();
    s.add_coupon("OFF10", 10).unwrap();
    s.add_stock("a", 10).unwrap();
    s.add_stock("b", 10).unwrap();
    s.place_order_with("o1", &[("a", 3), ("b", 2)], &OrderOptions { coupon: Some("OFF10".into()), ..Default::default() }).unwrap();
    s
}

#[test]
fn full_cancel() {
    let mut s = setup("s3_full");
    assert_eq!(s.cancel_order("o1"), Ok(()));
    assert_eq!(s.stock("a"), 10);
    assert_eq!(s.stock("b"), 10);
    assert_eq!(s.order("o1"), Some(Order { status: OrderStatus::Cancelled, lines: vec![] }));
    assert_eq!(s.order_total("o1"), Some(0));
    assert_eq!(s.refund_total("o1"), Some(297));
    assert_eq!(s.cancel_order("o1"), Err(ShopError::AlreadyCancelled));
    assert_eq!(s.cancel_order("missing"), Err(ShopError::UnknownOrder));
    assert_eq!(s.refund_total("missing"), None);
}

#[test]
fn partial_cancel_refunds_difference() {
    let mut s = setup("s3_partial");
    assert_eq!(s.cancel_lines("o1", &[("a", 1)]), Ok(()));
    assert_eq!(s.stock("a"), 8);
    assert_eq!(s.order("o1").unwrap(), Order { status: OrderStatus::Allocated, lines: lines(&[("a", 2), ("b", 2)]) });
    assert_eq!(s.order_total("o1"), Some(198));
    assert_eq!(s.refund_total("o1"), Some(99));
    s.cancel_lines("o1", &[("b", 1)]).unwrap();
    assert_eq!(s.order_total("o1"), Some(198));
    assert_eq!(s.refund_total("o1"), Some(99));
    s.cancel_lines("o1", &[("b", 1)]).unwrap();
    assert_eq!(s.order("o1").unwrap().lines, lines(&[("a", 2)]));
    assert_eq!(s.order_total("o1"), Some(198));
    assert_eq!(s.refund_total("o1"), Some(99));
}

#[test]
fn cancel_all_lines_cancels_order() {
    let mut s = setup("s3_all");
    s.cancel_lines("o1", &[("a", 3), ("b", 2)]).unwrap();
    assert_eq!(s.order("o1").unwrap().status, OrderStatus::Cancelled);
    assert_eq!(s.refund_total("o1"), Some(297));
    assert_eq!(s.cancel_lines("o1", &[("a", 1)]), Err(ShopError::AlreadyCancelled));
}

#[test]
fn invalid_partial_cancel_changes_nothing() {
    let mut s = setup("s3_invalid");
    for bad in [vec![("a", 4)], vec![("c", 1)], vec![("a", 0)], vec![("a", 1), ("a", 1)], vec![("a", 1), ("b", 3)]] {
        assert_eq!(s.cancel_lines("o1", &bad), Err(ShopError::InvalidCancel), "{bad:?}");
    }
    assert_eq!(s.cancel_lines("missing", &[("a", 1)]), Err(ShopError::UnknownOrder));
    assert_eq!(s.stock("a"), 7);
    assert_eq!(s.stock("b"), 8);
    assert_eq!(s.order("o1").unwrap().lines, lines(&[("a", 3), ("b", 2)]));
    assert_eq!(s.refund_total("o1"), Some(0));
}

#[test]
fn refunds_persist() {
    let path = temp_path("s3_persist");
    {
        let mut s = Shop::open(&path).unwrap();
        s.set_price("a", "100").unwrap();
        s.add_stock("a", 5).unwrap();
        s.place_order("o1", &[("a", 3)]).unwrap();
        s.cancel_lines("o1", &[("a", 1)]).unwrap();
    }
    let s = Shop::open(&path).unwrap();
    assert_eq!(s.refund_total("o1"), Some(110));
    assert_eq!(s.order_total("o1"), Some(220));
    assert_eq!(s.stock("a"), 3);
}
