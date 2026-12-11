fn rename(from: &str, to: &str) -> Command {
    Command::RenameSku { from: from.into(), to: to.into() }
}

fn reserve(id: &str, sku: &str, qty: u32, expires_at: u64) -> Command {
    Command::Reserve { reservation_id: id.into(), sku: sku.into(), qty, expires_at }
}

#[test]
fn rename_makes_old_name_an_alias() {
    let dir = temp_dir("s3-alias");
    let mut shop = Shop::open(&dir).unwrap();
    shop.execute("r", receive("a", 5)).unwrap();
    shop.execute("p", set_price("a", "100")).unwrap();
    shop.execute("o", place("o1", &[("a", 2)], None)).unwrap();
    shop.execute("v", reserve("res1", "a", 1, 10)).unwrap();
    let history = shop.history("a");
    assert_eq!(shop.execute("m", rename("a", "b")), Ok(Outcome::Done));
    assert_eq!((shop.stock("a"), shop.stock("b"), shop.reserved("a"), shop.reserved("b")), (2, 2, 1, 1));
    assert_eq!((shop.price("a"), shop.price("b")), (Some(yen("100")), Some(yen("100"))));
    assert_eq!(shop.history("b"), history);
    assert_eq!(shop.history("a"), history);
    assert_eq!(shop.order("o1").unwrap().lines, owned(&[("b", 2)]));
    assert_eq!(shop.reservation("res1").unwrap().sku, "b");
    shop.execute("r2", receive("a", 3)).unwrap();
    assert_eq!(shop.stock("b"), 5);
    assert_eq!(shop.execute("o2", place("o2", &[("a", 1), ("b", 1)], None)), Err(Error::DuplicateSku));
    assert_eq!(shop.execute("o3", place("o3", &[("a", 99)], None)), Err(Error::OutOfStock("b".into())));
    assert_eq!(shop.execute("x", Command::CancelLines { order_id: "o1".into(), lines: owned(&[("a", 1)]) }), Ok(Outcome::LinesCancelled { refund: yen("110") }));
    assert_eq!(shop.execute("x2", Command::CancelLines { order_id: "o1".into(), lines: owned(&[("a", 1), ("b", 1)]) }), Err(Error::InvalidCancel));
    shop.execute("p2", set_price("a", "120")).unwrap();
    assert_eq!(shop.price("b"), Some(yen("120")));
    shop.execute("o4", place("o4", &[("a", 1)], None)).unwrap();
    assert_eq!(shop.order("o4").unwrap().lines, owned(&[("b", 1)]));
    assert_eq!(shop.line_totals("o4"), Some(vec![("b".to_string(), yen("132"))]));
    assert_eq!(shop.history("b").len(), 6);
    assert_consistent(&shop, &dir, &["a", "b"]);
}

#[test]
fn renames_chain() {
    let dir = temp_dir("s3-chain");
    let mut shop = Shop::open(&dir).unwrap();
    shop.execute("r", receive("a", 5)).unwrap();
    shop.execute("m1", rename("a", "b")).unwrap();
    shop.execute("m2", rename("b", "c")).unwrap();
    shop.execute("r2", receive("a", 1)).unwrap();
    assert_eq!((shop.stock("a"), shop.stock("b"), shop.stock("c")), (6, 6, 6));
    shop.execute("v", reserve("res1", "a", 2, 9)).unwrap();
    assert_eq!(shop.reservation("res1").unwrap().sku, "c");
    assert_eq!(shop.execute("m3", rename("a", "d")), Err(Error::InvalidRename));
    assert_eq!(shop.execute("m4", rename("c", "b")), Err(Error::InvalidRename));
    assert_consistent(&shop, &dir, &["a", "c"]);
}

#[test]
fn invalid_renames_change_nothing() {
    let mut shop = Shop::open(temp_dir("s3-invalid")).unwrap();
    shop.execute("r1", receive("a", 5)).unwrap();
    shop.execute("r2", receive("b", 5)).unwrap();
    shop.execute("p1", set_price("a", "1")).unwrap();
    shop.execute("p2", set_price("b", "2")).unwrap();
    shop.execute("p3", set_price("e", "2")).unwrap();
    shop.execute("r3", receive("c", 5)).unwrap();
    shop.execute("o", place("o1", &[("c", 1), ("b", 1)], None)).unwrap();
    let before = shop.state_digest();
    assert_eq!(shop.execute("m1", rename("zz", "y")), Err(Error::UnknownSku));
    assert_eq!(shop.execute("m2", rename("a", "a")), Err(Error::InvalidRename));
    assert_eq!(shop.execute("m3", rename("a", "b")), Err(Error::PriceConflict));
    assert_eq!(shop.execute("m4", rename("c", "b")), Err(Error::InvalidRename));
    assert_eq!(shop.state_digest(), before);
    // 単価だけ設定した SKU も「現れた」名前で、同じ単価なら統合できる。
    assert_eq!(shop.execute("m5", rename("e", "b")), Ok(Outcome::Done));
    assert_eq!(shop.execute("m6", rename("e", "f")), Err(Error::InvalidRename));
}

#[test]
fn merge_combines_stock_price_and_history() {
    let dir = temp_dir("s3-merge");
    let mut shop = Shop::open(&dir).unwrap();
    shop.execute("r1", receive("a", 5)).unwrap(); // seq 1
    shop.execute("r2", receive("b", 3)).unwrap(); // seq 2
    shop.execute("p1", set_price("a", "10")).unwrap(); // seq 3
    shop.execute("o1", place("o1", &[("a", 1), ("b", 2)], None)).unwrap(); // seq 4
    shop.execute("x1", cancel("o1")).unwrap(); // seq 5
    shop.execute("v1", reserve("res1", "a", 2, 9)).unwrap(); // seq 6
    shop.execute("v2", reserve("res2", "b", 1, 9)).unwrap(); // seq 7
    shop.execute("o2", place("o2", &[("a", 1)], None)).unwrap(); // seq 8
    assert_eq!(shop.execute("m", rename("a", "b")), Ok(Outcome::Done)); // seq 9
    assert_eq!((shop.stock("b"), shop.reserved("b"), shop.price("b")), (4, 3, Some(yen("10"))));
    assert_eq!(
        moves(&shop, "b"),
        vec![
            (1, 5, MoveReason::Received, None),
            (2, 3, MoveReason::Received, None),
            (4, -2, MoveReason::Ordered, Some("o1".into())),
            (4, -1, MoveReason::Ordered, Some("o1".into())),
            (5, 2, MoveReason::Cancelled, Some("o1".into())),
            (5, 1, MoveReason::Cancelled, Some("o1".into())),
            (6, -2, MoveReason::Reserved, None),
            (7, -1, MoveReason::Reserved, None),
            (8, -1, MoveReason::Ordered, Some("o2".into())),
        ]
    );
    assert_eq!(shop.order("o2").unwrap().lines, owned(&[("b", 1)]));
    assert_eq!(shop.execute("t", Command::AdvanceClock { now: 9 }), Ok(Outcome::Expired { reservation_ids: vec!["res1".into(), "res2".into()] }));
    assert_eq!((shop.stock("a"), shop.reserved("a")), (7, 0));
    assert_eq!(shop.execute("m", rename("a", "b")), Ok(Outcome::Done));
    assert_consistent(&shop, &dir, &["a", "b"]);
    drop(shop);
    let shop = Shop::open(&dir).unwrap();
    assert_eq!((shop.stock("a"), shop.price("a")), (7, Some(yen("10"))));
}

#[test]
fn rename_survives_snapshot() {
    let dir = temp_dir("s3-snapshot");
    let mut shop = Shop::open(&dir).unwrap();
    shop.execute("r", receive("a", 5)).unwrap();
    shop.execute("m", rename("a", "b")).unwrap();
    shop.snapshot().unwrap();
    shop.execute("r2", receive("a", 1)).unwrap();
    drop(shop);
    let mut shop = Shop::open(&dir).unwrap();
    assert_eq!((shop.stock("a"), shop.stock("b")), (6, 6));
    assert_eq!(shop.execute("m2", rename("a", "c")), Err(Error::InvalidRename));
    assert_consistent(&shop, &dir, &["b"]);
}

#[test]
fn rename_on_previous_version_data() {
    let dir = base_data("s3-base");
    let mut shop = Shop::open(&dir).unwrap();
    assert_eq!(shop.execute("new-m1", rename("a", "b")), Err(Error::PriceConflict));
    assert_eq!(shop.execute("new-m2", rename("b", "bb")), Ok(Outcome::Done));
    assert_eq!((shop.stock("b"), shop.price("bb"), shop.history("b").len()), (5, Some(yen("0.5")), 3));
    assert_eq!(shop.execute("new-p", set_price("bb", "100")), Ok(Outcome::Done));
    assert_eq!(shop.execute("new-m3", rename("a", "bb")), Ok(Outcome::Done));
    assert_eq!((shop.stock("b"), shop.stock("a")), (14, 14));
    assert_eq!(shop.order("o2").unwrap().lines, owned(&[("bb", 1)]));
    assert_consistent(&shop, &dir, &["a", "bb"]);
}
