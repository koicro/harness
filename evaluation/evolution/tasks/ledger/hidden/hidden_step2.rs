fn cancel_lines(order_id: &str, lines: &[(&str, u32)]) -> Command {
    Command::CancelLines { order_id: order_id.into(), lines: owned(lines) }
}

fn sen(values: &[(&str, i64)]) -> Vec<(String, Money)> {
    values.iter().map(|(sku, s)| (sku.to_string(), Money::from_sen(*s))).collect()
}

fn priced(name: &str) -> (Shop, PathBuf) {
    let dir = temp_dir(name);
    let mut shop = Shop::open(&dir).unwrap();
    shop.execute("r1", receive("a", 10)).unwrap();
    shop.execute("r2", receive("b", 10)).unwrap();
    shop.execute("p1", set_price("a", "100")).unwrap();
    shop.execute("p2", set_price("b", "0.5")).unwrap();
    shop.execute("c1", coupon("OFF10", 10)).unwrap();
    shop.execute("o1", place("o1", &[("a", 3), ("b", 2)], Some("OFF10"))).unwrap();
    (shop, dir)
}

#[test]
fn partial_cancel_refunds_the_difference() {
    let (mut shop, dir) = priced("s2-partial");
    assert_eq!(shop.execute("x1", cancel_lines("o1", &[("a", 1)])), Ok(Outcome::LinesCancelled { refund: yen("99") }));
    let order = shop.order("o1").unwrap();
    assert_eq!((order.status, order.lines, order.total, order.refunded), (OrderStatus::Placed, owned(&[("a", 2), ("b", 2)]), yen("198.99"), yen("99")));
    assert_eq!(shop.stock("a"), 8);
    assert_eq!(shop.execute("x2", cancel_lines("o1", &[("b", 2)])), Ok(Outcome::LinesCancelled { refund: yen("0.99") }));
    assert_eq!(shop.order("o1").unwrap().lines, owned(&[("a", 2)]));
    assert_eq!(shop.execute("x3", cancel("o1")), Ok(Outcome::OrderCancelled { refund: yen("198") }));
    let order = shop.order("o1").unwrap();
    assert_eq!((order.status, order.total, order.refunded), (OrderStatus::Cancelled, yen("0"), yen("297.99")));
    assert_eq!((shop.stock("a"), shop.stock("b")), (10, 10));
    assert_eq!(moves(&shop, "b").last().cloned(), Some((8, 2, MoveReason::Cancelled, Some("o1".into()))));
    assert_consistent(&shop, &dir, &["a", "b"]);
}

#[test]
fn cancelling_every_line_cancels_the_order() {
    let (mut shop, dir) = priced("s2-all");
    shop.execute("x1", cancel_lines("o1", &[("b", 2), ("a", 3)])).unwrap();
    let order = shop.order("o1").unwrap();
    assert_eq!((order.status, order.lines.len(), order.total, order.refunded), (OrderStatus::Cancelled, 0, yen("0"), yen("297.99")));
    assert_eq!(shop.line_totals("o1"), Some(vec![]));
    assert_eq!(shop.execute("x2", cancel_lines("o1", &[("a", 1)])), Err(Error::AlreadyCancelled));
    assert_eq!(shop.execute("x3", cancel("o1")), Err(Error::AlreadyCancelled));
    assert_consistent(&shop, &dir, &["a", "b"]);
}

#[test]
fn invalid_partial_cancel_changes_nothing() {
    let (mut shop, _dir) = priced("s2-invalid");
    let before = shop.state_digest();
    for (n, lines) in [vec![], vec![("c", 1)], vec![("a", 0)], vec![("a", 4)], vec![("a", 1), ("a", 1)], vec![("a", 1), ("b", 3)]].into_iter().enumerate() {
        assert_eq!(shop.execute(&format!("bad{n}"), cancel_lines("o1", &lines)), Err(Error::InvalidCancel), "{lines:?}");
    }
    assert_eq!(shop.execute("bad-o", cancel_lines("nope", &[("a", 1)])), Err(Error::UnknownOrder));
    assert_eq!(shop.state_digest(), before);
}

#[test]
fn retrying_a_partial_cancel_has_no_extra_effect() {
    let (mut shop, dir) = priced("s2-retry");
    shop.execute("x1", cancel_lines("o1", &[("a", 1)])).unwrap();
    assert_eq!(shop.execute("x1", cancel_lines("o1", &[("a", 1)])), Ok(Outcome::LinesCancelled { refund: yen("99") }));
    assert_eq!(shop.stock("a"), 8);
    assert_eq!(shop.order("o1").unwrap().refunded, yen("99"));
    drop(shop);
    let mut shop = Shop::open(&dir).unwrap();
    assert_eq!(shop.execute("x1", cancel_lines("o1", &[("a", 1)])), Ok(Outcome::LinesCancelled { refund: yen("99") }));
    assert_eq!(shop.stock("a"), 8);
}

#[test]
fn line_totals_use_largest_remainder() {
    let mut shop = Shop::open(temp_dir("s2-lines")).unwrap();
    for sku in ["x", "y", "z", "p", "q", "r", "f"] {
        shop.execute(&format!("r-{sku}"), receive(sku, 10)).unwrap();
    }
    for (sku, price) in [("x", "0.10"), ("y", "0.10"), ("z", "0.10"), ("p", "0.07"), ("q", "0.13"), ("r", "0.05")] {
        shop.execute(&format!("p-{sku}"), set_price(sku, price)).unwrap();
    }
    shop.execute("c", coupon("C", 10)).unwrap();
    // 小計 30 銭、請求額 29 銭。9 銭ずつで 2 銭余り、端数が同じなので前の明細から。
    shop.execute("o1", place("o1", &[("x", 1), ("y", 1), ("z", 1)], Some("C"))).unwrap();
    assert_eq!(shop.order("o1").unwrap().total, Money::from_sen(29));
    assert_eq!(shop.line_totals("o1"), Some(sen(&[("x", 10), ("y", 10), ("z", 9)])));
    // 小計 7、13、10 銭、請求額 33 銭。7.7、14.3、11 → 端数の大きい p に 1 銭。
    shop.execute("o2", place("o2", &[("p", 1), ("q", 1), ("r", 2)], None)).unwrap();
    assert_eq!(shop.line_totals("o2"), Some(sen(&[("p", 8), ("q", 14), ("r", 11)])));
    // 単価のない明細だけなら 0。
    shop.execute("o3", place("o3", &[("f", 2)], None)).unwrap();
    assert_eq!(shop.line_totals("o3"), Some(sen(&[("f", 0)])));
    assert_eq!(shop.line_totals("nope"), None);
    // 一部取消の後も合計は請求額と一致する。
    // 返金額は取消前後の請求額の差（33 − 27 = 6 銭）。取り消した明細だけの請求額（5 銭）ではない。
    assert_eq!(shop.execute("x", cancel_lines("o2", &[("r", 1)])), Ok(Outcome::LinesCancelled { refund: Money::from_sen(6) }));
    let totals = shop.line_totals("o2").unwrap();
    assert_eq!(totals.iter().map(|(_, m)| m.sen()).sum::<i64>(), shop.order("o2").unwrap().total.sen());
    assert_eq!(totals, sen(&[("p", 8), ("q", 14), ("r", 5)]));
}

#[test]
fn line_totals_always_sum_to_total() {
    let mut shop = Shop::open(temp_dir("s2-sum")).unwrap();
    let prices = ["0.01", "0.03", "0.07", "1.11", "12.34", "0.99", "7.77", "123.45"];
    for (i, price) in prices.iter().enumerate() {
        shop.execute(&format!("r{i}"), receive(&format!("s{i}"), 1000)).unwrap();
        shop.execute(&format!("p{i}"), set_price(&format!("s{i}"), price)).unwrap();
    }
    for percent in [1u8, 3, 7, 33, 99] {
        shop.execute(&format!("c{percent}"), coupon(&format!("C{percent}"), percent)).unwrap();
    }
    let mut n = 0;
    for percent in [1u8, 3, 7, 33, 99] {
        for size in 2..=8usize {
            n += 1;
            let names: Vec<String> = (0..size).map(|i| format!("s{}", (i * 3 + n) % 8)).collect::<std::collections::BTreeSet<_>>().into_iter().collect();
            let lines: Vec<(&str, u32)> = names.iter().enumerate().map(|(i, s)| (s.as_str(), (i as u32 * 7 + n as u32) % 5 + 1)).collect();
            let id = format!("o{n}");
            shop.execute(&id, place(&id, &lines, Some(&format!("C{percent}")))).unwrap();
            let totals = shop.line_totals(&id).unwrap();
            assert_eq!(totals.iter().map(|(_, m)| m.sen()).sum::<i64>(), shop.order(&id).unwrap().total.sen(), "{lines:?} {percent}");
            assert_eq!(totals.iter().map(|(s, _)| s.as_str()).collect::<Vec<_>>(), lines.iter().map(|(s, _)| *s).collect::<Vec<_>>());
        }
    }
}

#[test]
fn orders_from_reservations_can_be_partially_cancelled() {
    let dir = temp_dir("s2-reserved");
    let mut shop = Shop::open(&dir).unwrap();
    shop.execute("r", receive("a", 5)).unwrap();
    shop.execute("p", set_price("a", "10")).unwrap();
    shop.execute("v", Command::Reserve { reservation_id: "res1".into(), sku: "a".into(), qty: 3, expires_at: 9 }).unwrap();
    shop.execute("k", Command::ConfirmReservation { reservation_id: "res1".into(), order_id: "o1".into(), coupon: None }).unwrap();
    assert_eq!(shop.execute("x", cancel_lines("o1", &[("a", 1)])), Ok(Outcome::LinesCancelled { refund: yen("11") }));
    assert_eq!((shop.stock("a"), shop.order("o1").unwrap().total), (3, yen("22")));
    assert_eq!(shop.line_totals("o1"), Some(vec![("a".to_string(), yen("22"))]));
    assert_consistent(&shop, &dir, &["a"]);
}

#[test]
fn partial_cancel_on_previous_version_data() {
    let dir = base_data("s2-base");
    let mut shop = Shop::open(&dir).unwrap();
    assert_eq!(shop.line_totals("o2"), Some(vec![("a".to_string(), yen("110"))]));
    assert_eq!(shop.line_totals("o1"), Some(vec![]));
    assert_eq!(shop.execute("new-x", cancel_lines("o2", &[("a", 1)])), Ok(Outcome::LinesCancelled { refund: yen("110") }));
    assert_eq!(shop.order("o2").unwrap().status, OrderStatus::Cancelled);
    assert_eq!(shop.stock("a"), 10);
    assert_consistent(&shop, &dir, &["a", "b"]);
}
