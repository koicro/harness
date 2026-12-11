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

fn backorder() -> OrderOptions {
    OrderOptions { allow_backorder: true, ..Default::default() }
}

#[test]
fn backorder_when_short() {
    let mut s = Shop::open(temp_path("s4_short")).unwrap();
    s.add_stock("a", 2).unwrap();
    assert_eq!(s.place_order_with("o1", &[("a", 3)], &backorder()), Ok(OrderStatus::Backordered));
    assert_eq!(s.stock("a"), 2);
    assert_eq!(s.order("o1").unwrap().status, OrderStatus::Backordered);
    assert_eq!(s.place_order_with("o2", &[("a", 2)], &backorder()), Ok(OrderStatus::Allocated));
    assert_eq!(s.stock("a"), 0);
    assert_eq!(s.place_order("o3", &[("a", 1)]), Err(ShopError::OutOfStock));
}

#[test]
fn restock_fills_in_order_and_skips() {
    let mut s = Shop::open(temp_path("s4_fifo")).unwrap();
    s.place_order_with("o1", &[("a", 5)], &backorder()).unwrap();
    s.place_order_with("o2", &[("a", 2)], &backorder()).unwrap();
    s.place_order_with("o3", &[("a", 2)], &backorder()).unwrap();
    s.add_stock("a", 3).unwrap();
    assert_eq!(s.order("o1").unwrap().status, OrderStatus::Backordered);
    assert_eq!(s.order("o2").unwrap().status, OrderStatus::Allocated);
    assert_eq!(s.order("o3").unwrap().status, OrderStatus::Backordered);
    assert_eq!(s.stock("a"), 1);
    s.add_stock("a", 4).unwrap();
    assert_eq!(s.order("o1").unwrap().status, OrderStatus::Allocated);
    assert_eq!(s.order("o3").unwrap().status, OrderStatus::Backordered);
    assert_eq!(s.stock("a"), 0);
}

#[test]
fn cancellation_returns_fill_backorders() {
    let mut s = Shop::open(temp_path("s4_cancel_fill")).unwrap();
    s.add_stock("a", 4).unwrap();
    s.place_order("o1", &[("a", 4)]).unwrap();
    s.place_order_with("o2", &[("a", 1)], &backorder()).unwrap();
    s.place_order_with("o3", &[("a", 3)], &backorder()).unwrap();
    s.cancel_lines("o1", &[("a", 1)]).unwrap();
    assert_eq!(s.order("o2").unwrap().status, OrderStatus::Allocated);
    assert_eq!(s.order("o3").unwrap().status, OrderStatus::Backordered);
    s.cancel_order("o1").unwrap();
    assert_eq!(s.order("o3").unwrap().status, OrderStatus::Allocated);
    assert_eq!(s.stock("a"), 0);
}

#[test]
fn cancelling_backorder_returns_nothing() {
    let mut s = Shop::open(temp_path("s4_charge")).unwrap();
    s.set_price("a", "100").unwrap();
    s.place_order_with("o1", &[("a", 2)], &backorder()).unwrap();
    assert_eq!(s.order_total("o1"), Some(220));
    assert_eq!(s.cancel_lines("o1", &[("a", 1)]), Err(ShopError::InvalidCancel));
    assert_eq!(s.cancel_order("o1"), Ok(()));
    assert_eq!(s.order("o1").unwrap().status, OrderStatus::Cancelled);
    assert_eq!(s.refund_total("o1"), Some(0));
    s.add_stock("a", 5).unwrap();
    assert_eq!(s.stock("a"), 5);
    assert_eq!(s.order("o1").unwrap().status, OrderStatus::Cancelled);
}

#[test]
fn filled_backorder_refunds_like_normal() {
    let mut s = Shop::open(temp_path("s4_refund")).unwrap();
    s.set_price("a", "100").unwrap();
    s.place_order_with("o1", &[("a", 2)], &backorder()).unwrap();
    s.set_price("a", "500").unwrap();
    s.add_stock("a", 2).unwrap();
    assert_eq!(s.order_total("o1"), Some(220));
    s.cancel_lines("o1", &[("a", 1)]).unwrap();
    assert_eq!(s.refund_total("o1"), Some(110));
}

#[test]
fn backorders_persist_in_order() {
    let path = temp_path("s4_persist");
    {
        let mut s = Shop::open(&path).unwrap();
        s.place_order_with("o1", &[("a", 2)], &backorder()).unwrap();
        s.place_order_with("o2", &[("a", 1)], &backorder()).unwrap();
    }
    let mut s = Shop::open(&path).unwrap();
    s.add_stock("a", 2).unwrap();
    assert_eq!(s.order("o1").unwrap().status, OrderStatus::Allocated);
    assert_eq!(s.order("o2").unwrap().status, OrderStatus::Backordered);
}
