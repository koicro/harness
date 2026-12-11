mod common;

use common::*;
use ledger::{Error, MoveReason, OrderStatus, Outcome, Shop};

fn stocked(name: &str) -> Shop {
    let mut shop = Shop::open(temp_dir(name)).unwrap();
    shop.execute("r1", receive("a", 10)).unwrap();
    shop.execute("r2", receive("b", 4)).unwrap();
    shop.execute("r3", set_price("a", "100")).unwrap();
    shop.execute("r4", set_price("b", "0.5")).unwrap();
    shop.execute("r5", coupon("OFF10", 10)).unwrap();
    shop
}

#[test]
fn places_order_with_coupon() {
    let mut shop = stocked("orders-place");
    let outcome = shop
        .execute("o1", place("o1", &[("a", 3), ("b", 2)], Some("OFF10")))
        .unwrap();
    assert_eq!(
        outcome,
        Outcome::OrderPlaced {
            total: yen("297.99")
        }
    );
    assert_eq!((shop.stock("a"), shop.stock("b")), (7, 2));
    let order = shop.order("o1").unwrap();
    assert_eq!(order.status, OrderStatus::Placed);
    assert_eq!(
        order.lines,
        vec![("a".to_string(), 3), ("b".to_string(), 2)]
    );
    assert_eq!(order.total, yen("297.99"));
}

#[test]
fn price_is_fixed_when_placed() {
    let mut shop = stocked("orders-fixed");
    shop.execute("o1", place("o1", &[("a", 1)], None)).unwrap();
    shop.execute("p", set_price("a", "300")).unwrap();
    assert_eq!(shop.order("o1").unwrap().total, yen("110"));
}

#[test]
fn rejects_invalid_orders_without_change() {
    let mut shop = stocked("orders-invalid");
    let before = shop.state_digest();
    assert_eq!(
        shop.execute("x1", place("o1", &[], None)),
        Err(Error::EmptyOrder)
    );
    assert_eq!(
        shop.execute("x2", place("o1", &[("a", 0)], None)),
        Err(Error::InvalidQuantity)
    );
    assert_eq!(
        shop.execute("x3", place("o1", &[("a", 1), ("a", 1)], None)),
        Err(Error::DuplicateSku)
    );
    assert_eq!(
        shop.execute("x4", place("o1", &[("a", 1)], Some("NOPE"))),
        Err(Error::UnknownCoupon)
    );
    assert_eq!(
        shop.execute("x5", place("o1", &[("a", 1), ("b", 5)], None)),
        Err(Error::OutOfStock("b".into()))
    );
    assert_eq!(
        shop.execute("x6", receive("a", 0)),
        Err(Error::InvalidQuantity)
    );
    assert_eq!(
        shop.execute("x7", coupon("Z", 0)),
        Err(Error::InvalidPercent)
    );
    assert_eq!(
        shop.execute("", receive("a", 1)),
        Err(Error::InvalidRequestId)
    );
    assert_eq!(shop.state_digest(), before);
    shop.execute("o1", place("o1", &[("a", 10), ("b", 4)], None))
        .unwrap();
    assert_eq!(
        shop.execute("o1b", place("o1", &[("a", 1)], None)),
        Err(Error::DuplicateOrder)
    );
}

#[test]
fn cancel_returns_stock_and_refunds() {
    let mut shop = stocked("orders-cancel");
    shop.execute("o1", place("o1", &[("a", 3), ("b", 2)], Some("OFF10")))
        .unwrap();
    assert_eq!(
        shop.execute("c1", cancel("o1")),
        Ok(Outcome::OrderCancelled {
            refund: yen("297.99")
        })
    );
    assert_eq!((shop.stock("a"), shop.stock("b")), (10, 4));
    let order = shop.order("o1").unwrap();
    assert_eq!(
        (order.status, order.lines.len(), order.total, order.refunded),
        (OrderStatus::Cancelled, 0, yen("0"), yen("297.99"))
    );
    assert_eq!(
        shop.execute("c2", cancel("o1")),
        Err(Error::AlreadyCancelled)
    );
    assert_eq!(shop.execute("c3", cancel("zz")), Err(Error::UnknownOrder));
}

#[test]
fn history_records_every_move() {
    let mut shop = stocked("orders-history");
    shop.execute("o1", place("o1", &[("a", 3)], None)).unwrap();
    shop.execute("c1", cancel("o1")).unwrap();
    let moves: Vec<_> = shop
        .history("a")
        .into_iter()
        .map(|m| (m.delta, m.reason, m.order_id))
        .collect();
    assert_eq!(
        moves,
        vec![
            (10, MoveReason::Received, None),
            (-3, MoveReason::Ordered, Some("o1".into())),
            (3, MoveReason::Cancelled, Some("o1".into()))
        ]
    );
    assert!(shop.history("zz").is_empty());
}

#[test]
fn large_amounts_do_not_overflow() {
    let mut shop = Shop::open(temp_dir("orders-large")).unwrap();
    shop.execute("r", receive("a", u32::MAX)).unwrap();
    shop.execute("p", set_price("a", "99999999.99")).unwrap();
    // 9_999_999_999 銭 × 4_294_967_295 × 1.1 は i64 の銭に収まらない。
    assert_eq!(
        shop.execute("o", place("o", &[("a", u32::MAX)], None)),
        Err(Error::AmountTooLarge)
    );
    shop.execute("o2", place("o2", &[("a", 700_000)], None))
        .unwrap();
    assert_eq!(
        shop.order("o2").unwrap().total.sen(),
        9_999_999_999 * 700_000 * 110 / 100
    );
}
