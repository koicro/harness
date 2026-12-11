fn reserve(id: &str, sku: &str, qty: u32, expires_at: u64) -> Command {
    Command::Reserve { reservation_id: id.into(), sku: sku.into(), qty, expires_at }
}

fn release(id: &str) -> Command {
    Command::Release { reservation_id: id.into() }
}

fn confirm(id: &str, order_id: &str, coupon: Option<&str>) -> Command {
    Command::ConfirmReservation { reservation_id: id.into(), order_id: order_id.into(), coupon: coupon.map(str::to_string) }
}

fn advance(now: u64) -> Command {
    Command::AdvanceClock { now }
}

fn view(sku: &str, qty: u32, expires_at: u64, status: ReservationStatus) -> ReservationView {
    ReservationView { sku: sku.into(), qty, expires_at, status }
}

#[test]
fn reserve_and_release() {
    let dir = temp_dir("s1-release");
    let mut shop = Shop::open(&dir).unwrap();
    shop.execute("r", receive("a", 10)).unwrap();
    assert_eq!(shop.execute("v1", reserve("res1", "a", 3, 100)), Ok(Outcome::Done));
    assert_eq!((shop.stock("a"), shop.reserved("a")), (7, 3));
    assert_eq!(shop.reservation("res1"), Some(view("a", 3, 100, ReservationStatus::Active)));
    assert_eq!(shop.execute("o", place("o1", &[("a", 8)], None)), Err(Error::OutOfStock("a".into())));
    assert_eq!(shop.execute("l1", release("res1")), Ok(Outcome::Done));
    assert_eq!((shop.stock("a"), shop.reserved("a")), (10, 0));
    assert_eq!(shop.reservation("res1").unwrap().status, ReservationStatus::Released);
    assert_eq!(shop.execute("l2", release("res1")), Err(Error::ReservationClosed));
    assert_eq!(shop.execute("l3", release("nope")), Err(Error::UnknownReservation));
    assert_eq!(shop.reservation("nope"), None);
    assert_consistent(&shop, &dir, &["a"]);
}

#[test]
fn invalid_reservations_change_nothing() {
    let mut shop = Shop::open(temp_dir("s1-invalid")).unwrap();
    shop.execute("r", receive("a", 2)).unwrap();
    shop.execute("v", reserve("res1", "a", 1, 5)).unwrap();
    shop.execute("l", release("res1")).unwrap();
    let before = shop.state_digest();
    assert_eq!(shop.execute("x1", reserve("res2", "a", 0, 5)), Err(Error::InvalidQuantity));
    assert_eq!(shop.execute("x2", reserve("res1", "a", 1, 5)), Err(Error::DuplicateReservation));
    assert_eq!(shop.execute("x3", reserve("res2", "a", 1, 0)), Err(Error::InvalidExpiry));
    assert_eq!(shop.execute("x4", reserve("res2", "a", 3, 5)), Err(Error::OutOfStock("a".into())));
    assert_eq!(shop.execute("x5", reserve("res2", "zz", 1, 5)), Err(Error::OutOfStock("zz".into())));
    assert_eq!(shop.state_digest(), before);
}

#[test]
fn clock_expires_in_order() {
    let dir = temp_dir("s1-clock");
    let mut shop = Shop::open(&dir).unwrap();
    assert_eq!(shop.now(), 0);
    shop.execute("r", receive("a", 10)).unwrap();
    shop.execute("v2", reserve("res2", "a", 1, 50)).unwrap();
    shop.execute("v3", reserve("res3", "a", 1, 30)).unwrap();
    shop.execute("v1", reserve("res1", "a", 1, 30)).unwrap();
    shop.execute("v4", reserve("res4", "a", 1, 80)).unwrap();
    shop.execute("v5", reserve("res5", "a", 1, 31)).unwrap();
    shop.execute("l5", release("res5")).unwrap();
    assert_eq!(shop.stock("a"), 6);
    assert_eq!(shop.execute("t1", advance(30)), Ok(Outcome::Expired { reservation_ids: vec!["res1".into(), "res3".into()] }));
    assert_eq!((shop.stock("a"), shop.reserved("a"), shop.now()), (8, 2, 30));
    assert_eq!(shop.execute("t2", advance(60)), Ok(Outcome::Expired { reservation_ids: vec!["res2".into()] }));
    assert_eq!(shop.execute("t3", advance(10)), Err(Error::ClockWentBackwards));
    assert_eq!(shop.execute("t4", advance(60)), Ok(Outcome::Expired { reservation_ids: vec![] }));
    assert_eq!(shop.execute("x", reserve("res6", "a", 1, 60)), Err(Error::InvalidExpiry));
    assert_eq!(shop.reservation("res1").unwrap().status, ReservationStatus::Expired);
    assert_eq!(shop.reservation("res4").unwrap().status, ReservationStatus::Active);
    assert_eq!(shop.execute("l1", release("res1")), Err(Error::ReservationClosed));
    // 同じ request_id の再実行は記録した結果を返す。違う時刻なら衝突。
    assert_eq!(shop.execute("t1", advance(30)), Ok(Outcome::Expired { reservation_ids: vec!["res1".into(), "res3".into()] }));
    assert_eq!(shop.execute("t1", advance(31)), Err(Error::RequestConflict));
    assert_eq!((shop.stock("a"), shop.reserved("a"), shop.now()), (9, 1, 60));
    assert_consistent(&shop, &dir, &["a"]);
    drop(shop);
    let shop = Shop::open(&dir).unwrap();
    assert_eq!((shop.stock("a"), shop.reserved("a"), shop.now()), (9, 1, 60));
}

#[test]
fn confirm_turns_reservation_into_order() {
    let dir = temp_dir("s1-confirm");
    let mut shop = Shop::open(&dir).unwrap();
    shop.execute("r", receive("a", 10)).unwrap();
    shop.execute("p1", set_price("a", "100")).unwrap();
    shop.execute("c", coupon("C", 10)).unwrap();
    shop.execute("v1", reserve("res1", "a", 2, 100)).unwrap();
    shop.execute("v2", reserve("res2", "a", 1, 100)).unwrap();
    shop.execute("p2", set_price("a", "150")).unwrap();
    shop.execute("o", place("o1", &[("a", 1)], None)).unwrap();
    assert_eq!(shop.execute("k0", confirm("res2", "o1", None)), Err(Error::DuplicateOrder));
    assert_eq!(shop.execute("k1", confirm("res2", "o3", Some("NOPE"))), Err(Error::UnknownCoupon));
    assert_eq!(shop.execute("k2", confirm("nope", "o3", None)), Err(Error::UnknownReservation));
    assert_eq!(shop.reservation("res2").unwrap().status, ReservationStatus::Active);
    assert_eq!(shop.execute("k3", confirm("res1", "o2", Some("C"))), Ok(Outcome::OrderPlaced { total: yen("297") }));
    assert_eq!((shop.stock("a"), shop.reserved("a")), (6, 1));
    assert_eq!(shop.reservation("res1").unwrap().status, ReservationStatus::Confirmed);
    let order = shop.order("o2").unwrap();
    assert_eq!((order.status, order.lines.clone(), order.total), (OrderStatus::Placed, owned(&[("a", 2)]), yen("297")));
    assert_eq!(shop.execute("k4", confirm("res1", "o4", None)), Err(Error::ReservationClosed));
    shop.execute("p3", set_price("a", "999")).unwrap();
    assert_eq!(shop.order("o2").unwrap().total, yen("297"));
    assert_eq!(shop.execute("x", cancel("o2")), Ok(Outcome::OrderCancelled { refund: yen("297") }));
    assert_eq!(shop.stock("a"), 8);
    shop.execute("t", advance(100)).unwrap();
    assert_eq!(shop.execute("k5", confirm("res2", "o5", None)), Err(Error::ReservationClosed));
    assert_eq!(shop.stock("a"), 9);
    assert_consistent(&shop, &dir, &["a"]);
}

#[test]
fn history_records_reservations() {
    let mut shop = Shop::open(temp_dir("s1-history")).unwrap();
    shop.execute("r", receive("a", 5)).unwrap();
    shop.execute("v1", reserve("res1", "a", 2, 10)).unwrap();
    shop.execute("v2", reserve("res2", "a", 1, 20)).unwrap();
    shop.execute("l", release("res1")).unwrap();
    shop.execute("k", confirm("res2", "o1", None)).unwrap();
    shop.execute("x", cancel("o1")).unwrap();
    assert_eq!(
        moves(&shop, "a"),
        vec![
            (1, 5, MoveReason::Received, None),
            (2, -2, MoveReason::Reserved, None),
            (3, -1, MoveReason::Reserved, None),
            (4, 2, MoveReason::Unreserved, None),
            (6, 1, MoveReason::Cancelled, Some("o1".into())),
        ]
    );
    assert_eq!(shop.stock("a"), 5);
}

#[test]
fn reservations_survive_snapshot_and_reopen() {
    let dir = temp_dir("s1-persist");
    let mut shop = Shop::open(&dir).unwrap();
    shop.execute("r", receive("a", 5)).unwrap();
    shop.execute("v1", reserve("res1", "a", 2, 10)).unwrap();
    shop.execute("t", advance(3)).unwrap();
    shop.snapshot().unwrap();
    shop.execute("v2", reserve("res2", "a", 1, 5)).unwrap();
    drop(shop);
    let mut shop = Shop::open(&dir).unwrap();
    assert_eq!((shop.stock("a"), shop.reserved("a"), shop.now()), (2, 3, 3));
    assert_eq!(shop.execute("t2", advance(5)), Ok(Outcome::Expired { reservation_ids: vec!["res2".into()] }));
    assert_eq!(shop.execute("v1", reserve("res1", "a", 2, 10)), Ok(Outcome::Done));
    assert_eq!(shop.stock("a"), 3);
    // スナップショットから戻した予約も期限で切れる。
    assert_eq!(shop.execute("t3", advance(10)), Ok(Outcome::Expired { reservation_ids: vec!["res1".into()] }));
    assert_eq!((shop.stock("a"), shop.reserved("a")), (5, 0));
    assert_consistent(&shop, &dir, &["a"]);
}

#[test]
fn expiry_is_reported_by_deadline() {
    let mut shop = Shop::open(temp_dir("s1-deadline")).unwrap();
    shop.execute("r", receive("a", 5)).unwrap();
    shop.execute("v1", reserve("m-mid", "a", 1, 20)).unwrap();
    shop.execute("v2", reserve("a-last", "a", 1, 25)).unwrap();
    shop.execute("v3", reserve("z-first", "a", 1, 10)).unwrap();
    assert_eq!(
        shop.execute("t", advance(30)),
        Ok(Outcome::Expired { reservation_ids: vec!["z-first".into(), "m-mid".into(), "a-last".into()] })
    );
}

/// 種の版が保存したデータ（ログとスナップショット）を開いて使い続けられる。
#[test]
fn opens_data_saved_by_the_previous_version() {
    let dir = base_data("s1-base");
    let mut shop = Shop::open(&dir).unwrap();
    assert_eq!((shop.stock("a"), shop.stock("b"), shop.reserved("a"), shop.now()), (9, 5, 0, 0));
    assert_eq!(shop.order("o1").unwrap().refunded, yen("297.99"));
    assert_eq!(shop.order("o2").unwrap().total, yen("110"));
    assert_eq!(shop.history("a").len(), 4);
    shop.execute("new-v", reserve("res1", "a", 4, 7)).unwrap();
    shop.execute("new-t", advance(7)).unwrap();
    shop.execute("new-w", reserve("res2", "b", 5, 9)).unwrap();
    assert_eq!((shop.stock("a"), shop.stock("b"), shop.reserved("b")), (9, 0, 5));
    assert_consistent(&shop, &dir, &["a", "b"]);
}
