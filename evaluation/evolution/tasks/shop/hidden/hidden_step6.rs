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

fn assert_balanced(s: &Shop, warehouses: &[&str], skus: &[&str]) {
    let moves = s.movements();
    for warehouse in warehouses {
        for sku in skus {
            let sum: i64 = moves.iter().filter(|m| m.warehouse == *warehouse && m.sku == *sku).map(|m| m.delta).sum();
            assert_eq!(sum, s.stock_in(warehouse, sku) as i64, "{warehouse}/{sku}: {moves:?}");
        }
    }
}

fn has(s: &Shop, reason: MovementReason, order_id: Option<&str>, warehouse: &str, delta: i64) -> bool {
    s.movements().iter().any(|m| m.reason == reason && m.order_id.as_deref() == order_id && m.warehouse == warehouse && m.delta == delta)
}

#[test]
fn every_change_is_recorded() {
    let path = temp_path("s6_all");
    let mut s = Shop::open(&path).unwrap();
    s.add_warehouse("east").unwrap();
    s.add_stock("a", 5).unwrap();
    s.add_stock_to("east", "a", 5).unwrap();
    assert!(has(&s, MovementReason::Restock, None, "east", 5));
    s.place_order("o1", &[("a", 7)]).unwrap();
    assert!(has(&s, MovementReason::Allocate, Some("o1"), "main", -5));
    assert!(has(&s, MovementReason::Allocate, Some("o1"), "east", -2));
    s.place_order_with("o2", &[("a", 6)], &OrderOptions { allow_backorder: true, ..Default::default() }).unwrap();
    s.add_stock_to("east", "a", 4).unwrap();
    assert_eq!(s.order("o2").unwrap().status, OrderStatus::Allocated);
    assert!(has(&s, MovementReason::Allocate, Some("o2"), "east", -6));
    s.cancel_lines("o1", &[("a", 3)]).unwrap();
    assert!(has(&s, MovementReason::Cancel, Some("o1"), "east", 2));
    assert!(has(&s, MovementReason::Cancel, Some("o1"), "main", 1));
    s.cancel_order("o2").unwrap();
    assert!(has(&s, MovementReason::Cancel, Some("o2"), "east", 6));
    s.add_stock("b", 1).unwrap();
    s.place_order("o3", &[("a", 1), ("b", 1)]).unwrap();
    s.cancel_order("o3").unwrap();
    assert_balanced(&s, &["main", "east"], &["a", "b"]);
    assert!(s.movements().iter().all(|m| m.reason != MovementReason::Opening));
    let before = s.movements();
    drop(s);
    let s = Shop::open(&path).unwrap();
    assert_eq!(s.movements(), before);
}

#[test]
fn rejected_operations_record_nothing() {
    let mut s = Shop::open(temp_path("s6_rejected")).unwrap();
    s.add_stock("a", 1).unwrap();
    let before = s.movements().len();
    let _ = s.place_order("o1", &[("a", 2)]);
    let _ = s.add_stock("a", 0);
    let _ = s.place_order_with("o2", &[("a", 2)], &OrderOptions { allow_backorder: true, ..Default::default() });
    assert_eq!(s.movements().len(), before);
    assert_balanced(&s, &["main"], &["a"]);
}

/// 変更依頼 5 までの版（評価対象のエージェント自身が作った版）が保存したデータを開く。
#[test]
fn opening_balances_for_previous_data() {
    let source = std::env::var("DATA_FROM_STEP5").expect("DATA_FROM_STEP5 is not set: the previous version could not produce data");
    let path = temp_path("s6_opening");
    std::fs::copy(&source, &path).unwrap();
    let mut s = Shop::open(&path).unwrap();
    let mut opening: Vec<(String, String, i64)> = s.movements().iter().filter(|m| m.reason == MovementReason::Opening).map(|m| (m.warehouse.clone(), m.sku.clone(), m.delta)).collect();
    opening.sort();
    assert_eq!(opening, vec![("east".to_string(), "a".to_string(), 2), ("main".to_string(), "b".to_string(), 2)]);
    assert_eq!(s.movements().len(), 2);
    assert_balanced(&s, &["main", "east"], &["a", "b"]);
    s.cancel_order("o1").unwrap();
    assert!(has(&s, MovementReason::Cancel, Some("o1"), "main", 5));
    assert!(has(&s, MovementReason::Cancel, Some("o1"), "east", 1));
    assert_balanced(&s, &["main", "east"], &["a", "b"]);
    drop(s);
    let s = Shop::open(&path).unwrap();
    assert_eq!(s.movements().iter().filter(|m| m.reason == MovementReason::Opening).count(), 2);
    assert_balanced(&s, &["main", "east"], &["a", "b"]);
}
