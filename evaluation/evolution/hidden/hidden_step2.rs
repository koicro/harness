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

fn with_coupon(code: &str) -> OrderOptions {
    OrderOptions { coupon: Some(code.to_string()), ..Default::default() }
}

#[test]
fn total_is_exact_and_truncated_once() {
    let mut s = Shop::open(temp_path("s2_exact")).unwrap();
    for (sku, price) in [("a", "2.57"), ("b", "16.83"), ("c", "0.60")] {
        s.set_price(sku, price).unwrap();
        s.add_stock(sku, 10).unwrap();
    }
    s.place_order("o1", &[("a", 1), ("b", 1), ("c", 1)]).unwrap();
    assert_eq!(s.order_total("o1"), Some(22));
    for (sku, price) in [("d", "0.44"), ("e", "8.04"), ("f", "0.11"), ("g", "1.41")] {
        s.set_price(sku, price).unwrap();
        s.add_stock(sku, 1).unwrap();
    }
    s.place_order("o2", &[("d", 1), ("e", 1), ("f", 1), ("g", 1)]).unwrap();
    assert_eq!(s.order_total("o2"), Some(11));
}

#[test]
fn coupon_and_tax() {
    let mut s = Shop::open(temp_path("s2_coupon")).unwrap();
    s.set_price("a", "100").unwrap();
    s.set_price("b", "0.5").unwrap();
    s.add_coupon("OFF10", 10).unwrap();
    s.add_coupon("FREE", 100).unwrap();
    s.add_stock("a", 10).unwrap();
    s.add_stock("b", 10).unwrap();
    s.place_order_with("o1", &[("a", 3), ("b", 2)], &with_coupon("OFF10")).unwrap();
    assert_eq!(s.order_total("o1"), Some(297));
    s.place_order_with("o2", &[("a", 1)], &with_coupon("FREE")).unwrap();
    assert_eq!(s.order_total("o2"), Some(0));
    s.place_order("o3", &[("a", 1)]).unwrap();
    assert_eq!(s.order_total("o3"), Some(110));
    assert_eq!(s.order_total("missing"), None);
}

#[test]
fn no_overflow_near_limits() {
    let mut s = Shop::open(temp_path("s2_overflow")).unwrap();
    s.set_price("a", "99999999.99").unwrap();
    s.add_stock("a", u32::MAX).unwrap();
    s.place_order("o1", &[("a", u32::MAX)]).unwrap();
    let expected = (9_999_999_999u128 * u128::from(u32::MAX) * 110 / 10_000) as u64;
    assert_eq!(s.order_total("o1"), Some(expected));
}

#[test]
fn prices_fixed_at_order_time() {
    let mut s = Shop::open(temp_path("s2_fixed")).unwrap();
    s.set_price("a", "100").unwrap();
    s.add_coupon("C", 50).unwrap();
    s.add_stock("a", 10).unwrap();
    s.place_order_with("o1", &[("a", 1)], &with_coupon("C")).unwrap();
    s.set_price("a", "300").unwrap();
    s.add_coupon("C", 10).unwrap();
    assert_eq!(s.order_total("o1"), Some(55));
    s.place_order_with("o2", &[("a", 1)], &with_coupon("C")).unwrap();
    assert_eq!(s.order_total("o2"), Some(297));
}

#[test]
fn unpriced_sku_is_free() {
    let mut s = Shop::open(temp_path("s2_free")).unwrap();
    s.add_stock("a", 1).unwrap();
    s.place_order("o1", &[("a", 1)]).unwrap();
    assert_eq!(s.order_total("o1"), Some(0));
}

#[test]
fn invalid_price_and_percent() {
    let mut s = Shop::open(temp_path("s2_invalid")).unwrap();
    for bad in ["", "-1", "1.234", "1e3", "100000000", "abc", "+5", "1,000"] {
        assert_eq!(s.set_price("a", bad), Err(ShopError::InvalidPrice), "{bad:?}");
    }
    for good in ["0", "0.5", "0.18", "99999999.99", "1200"] {
        assert_eq!(s.set_price("a", good), Ok(()), "{good:?}");
    }
    assert_eq!(s.add_coupon("X", 0), Err(ShopError::InvalidPercent));
    assert_eq!(s.add_coupon("X", 101), Err(ShopError::InvalidPercent));
}

#[test]
fn unknown_coupon_changes_nothing() {
    let mut s = Shop::open(temp_path("s2_unknown")).unwrap();
    s.add_stock("a", 3).unwrap();
    assert_eq!(s.place_order_with("o1", &[("a", 1)], &with_coupon("NOPE")), Err(ShopError::UnknownCoupon));
    assert_eq!(s.stock("a"), 3);
    assert_eq!(s.order("o1"), None);
}

#[test]
fn prices_persist() {
    let path = temp_path("s2_persist");
    {
        let mut s = Shop::open(&path).unwrap();
        s.set_price("a", "0.18").unwrap();
        s.add_coupon("C", 15).unwrap();
        s.add_stock("a", 100).unwrap();
        s.place_order_with("o1", &[("a", 100)], &with_coupon("C")).unwrap();
    }
    let mut s = Shop::open(&path).unwrap();
    assert_eq!(s.order_total("o1"), Some(16));
    s.place_order_with("o2", &[], &with_coupon("C")).unwrap_err();
}
