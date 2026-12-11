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
fn warehouses_and_priority() {
    let mut s = Shop::open(temp_path("s5_priority")).unwrap();
    assert_eq!(s.add_warehouse("east"), Ok(()));
    assert_eq!(s.add_warehouse("east"), Err(ShopError::DuplicateWarehouse));
    assert_eq!(s.add_warehouse("main"), Err(ShopError::DuplicateWarehouse));
    assert_eq!(s.add_stock_to("west", "a", 1), Err(ShopError::UnknownWarehouse));
    s.add_warehouse("west").unwrap();
    s.add_stock("a", 2).unwrap();
    s.add_stock_to("east", "a", 3).unwrap();
    s.add_stock_to("west", "a", 4).unwrap();
    assert_eq!(s.stock("a"), 9);
    assert_eq!(s.stock_in("nowhere", "a"), 0);
    s.place_order("o1", &[("a", 6)]).unwrap();
    assert_eq!((s.stock_in("main", "a"), s.stock_in("east", "a"), s.stock_in("west", "a")), (0, 0, 3));
}

#[test]
fn cancel_returns_to_original_warehouses() {
    let mut s = Shop::open(temp_path("s5_cancel")).unwrap();
    s.add_warehouse("east").unwrap();
    s.add_warehouse("west").unwrap();
    s.add_stock("a", 2).unwrap();
    s.add_stock_to("east", "a", 3).unwrap();
    s.add_stock_to("west", "a", 4).unwrap();
    s.place_order("o1", &[("a", 7)]).unwrap();
    s.cancel_lines("o1", &[("a", 3)]).unwrap();
    assert_eq!((s.stock_in("main", "a"), s.stock_in("east", "a"), s.stock_in("west", "a")), (0, 1, 4));
    s.cancel_order("o1").unwrap();
    assert_eq!((s.stock_in("main", "a"), s.stock_in("east", "a"), s.stock_in("west", "a")), (2, 3, 4));
}

#[test]
fn backorder_filled_from_any_warehouse() {
    let mut s = Shop::open(temp_path("s5_backorder")).unwrap();
    s.add_warehouse("east").unwrap();
    s.add_stock("a", 1).unwrap();
    s.place_order_with("o1", &[("a", 3)], &OrderOptions { allow_backorder: true, ..Default::default() }).unwrap();
    s.add_stock_to("east", "a", 2).unwrap();
    assert_eq!(s.order("o1").unwrap().status, OrderStatus::Allocated);
    assert_eq!((s.stock_in("main", "a"), s.stock_in("east", "a")), (0, 0));
    s.cancel_lines("o1", &[("a", 1)]).unwrap();
    assert_eq!((s.stock_in("main", "a"), s.stock_in("east", "a")), (0, 1));
}

#[test]
fn warehouses_persist() {
    let path = temp_path("s5_persist");
    {
        let mut s = Shop::open(&path).unwrap();
        s.add_warehouse("east").unwrap();
        s.add_stock_to("east", "a", 3).unwrap();
        s.place_order("o1", &[("a", 2)]).unwrap();
    }
    let mut s = Shop::open(&path).unwrap();
    assert_eq!(s.stock_in("east", "a"), 1);
    assert_eq!(s.add_warehouse("east"), Err(ShopError::DuplicateWarehouse));
    s.cancel_order("o1").unwrap();
    assert_eq!(s.stock_in("east", "a"), 3);
}

/// 変更依頼 4 までの版（評価対象のエージェント自身が作った版）が保存したデータを開く。
#[test]
fn opens_data_saved_by_previous_version() {
    let source = std::env::var("DATA_FROM_STEP4").expect("DATA_FROM_STEP4 is not set: the previous version could not produce data");
    let path = temp_path("s5_migration");
    std::fs::copy(&source, &path).unwrap();
    let mut s = Shop::open(&path).unwrap();
    assert_eq!((s.stock("a"), s.stock_in("main", "a"), s.stock("b"), s.stock_in("main", "b")), (6, 6, 2, 2));
    assert_eq!(s.order("o1").unwrap(), Order { status: OrderStatus::Allocated, lines: lines(&[("a", 3), ("b", 2)]) });
    assert_eq!(s.order_total("o1"), Some(297));
    assert_eq!(s.order("o2").unwrap().lines, lines(&[("a", 1)]));
    assert_eq!(s.refund_total("o2"), Some(110));
    assert_eq!(s.order("o3").unwrap().status, OrderStatus::Backordered);
    assert_eq!(s.order("o4").unwrap().status, OrderStatus::Cancelled);
    assert_eq!(s.refund_total("o4"), Some(110));
    s.add_warehouse("east").unwrap();
    s.add_stock_to("east", "b", 3).unwrap();
    assert_eq!(s.order("o3").unwrap().status, OrderStatus::Allocated);
    assert_eq!((s.stock_in("main", "b"), s.stock_in("east", "b")), (0, 0));
    s.cancel_order("o1").unwrap();
    assert_eq!((s.stock_in("main", "a"), s.stock_in("main", "b")), (9, 2));
    s.cancel_lines("o3", &[("b", 4)]).unwrap();
    assert_eq!((s.stock_in("main", "b"), s.stock_in("east", "b")), (3, 3));
    drop(s);
    let s = Shop::open(&path).unwrap();
    assert_eq!((s.stock_in("main", "b"), s.stock_in("east", "b"), s.stock("a")), (3, 3, 9));
}
