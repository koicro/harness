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

#[test]
fn stock_starts_empty_and_grows() {
    let mut s = Shop::open(temp_path("s1_stock")).unwrap();
    assert_eq!(s.stock("a"), 0);
    s.add_stock("a", 5).unwrap();
    s.add_stock("a", 3).unwrap();
    assert_eq!(s.stock("a"), 8);
    assert_eq!(s.add_stock("a", 0), Err(ShopError::InvalidQuantity));
    assert_eq!(s.stock("a"), 8);
}

#[test]
fn order_allocates_all_lines() {
    let mut s = Shop::open(temp_path("s1_alloc")).unwrap();
    s.add_stock("a", 5).unwrap();
    s.add_stock("b", 2).unwrap();
    assert_eq!(s.place_order("o1", &[("b", 2), ("a", 3)]), Ok(OrderStatus::Allocated));
    assert_eq!(s.stock("a"), 2);
    assert_eq!(s.stock("b"), 0);
    assert_eq!(s.order("o1"), Some(Order { status: OrderStatus::Allocated, lines: lines(&[("b", 2), ("a", 3)]) }));
    assert_eq!(s.order("missing"), None);
}

#[test]
fn shortage_changes_nothing() {
    let mut s = Shop::open(temp_path("s1_short")).unwrap();
    s.add_stock("a", 5).unwrap();
    s.add_stock("b", 1).unwrap();
    assert_eq!(s.place_order("o1", &[("a", 2), ("b", 2)]), Err(ShopError::OutOfStock));
    assert_eq!(s.place_order("o2", &[("a", 1), ("c", 1)]), Err(ShopError::OutOfStock));
    assert_eq!(s.stock("a"), 5);
    assert_eq!(s.stock("b"), 1);
    assert_eq!(s.order("o1"), None);
    assert_eq!(s.place_order("o1", &[("a", 5)]), Ok(OrderStatus::Allocated));
}

#[test]
fn invalid_orders_rejected() {
    let mut s = Shop::open(temp_path("s1_invalid")).unwrap();
    s.add_stock("a", 5).unwrap();
    assert_eq!(s.place_order("o1", &[]), Err(ShopError::EmptyOrder));
    assert_eq!(s.place_order("o1", &[("a", 0)]), Err(ShopError::InvalidQuantity));
    assert_eq!(s.place_order("o1", &[("a", 1), ("a", 1)]), Err(ShopError::DuplicateSku));
    s.place_order("o1", &[("a", 1)]).unwrap();
    assert_eq!(s.place_order("o1", &[("a", 1)]), Err(ShopError::DuplicateOrder));
    assert_eq!(s.stock("a"), 4);
}

#[test]
fn state_persists() {
    let path = temp_path("s1_persist");
    {
        let mut s = Shop::open(&path).unwrap();
        s.add_stock("a", 5).unwrap();
        s.place_order("o1", &[("a", 2)]).unwrap();
    }
    let s = Shop::open(&path).unwrap();
    assert_eq!(s.stock("a"), 3);
    assert_eq!(s.order("o1").unwrap().lines, lines(&[("a", 2)]));
}

#[test]
fn error_is_std_error() {
    fn takes(_: &dyn std::error::Error) {}
    takes(&ShopError::OutOfStock);
    assert!(!ShopError::OutOfStock.to_string().is_empty());
}
