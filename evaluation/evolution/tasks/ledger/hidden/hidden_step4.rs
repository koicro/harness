use serde_json::Value;

fn numbers(value: &Value, out: &mut Vec<String>) {
    match value {
        Value::Number(n) => out.push(n.to_string()),
        Value::Array(items) => items.iter().for_each(|v| numbers(v, out)),
        Value::Object(map) => map.values().for_each(|v| numbers(v, out)),
        _ => {}
    }
}

fn lines_of(dir: &Path) -> Vec<String> {
    fs::read_to_string(dir.join("events.jsonl")).unwrap().lines().map(str::to_string).collect()
}

/// 金額 (銭, 10進文字列) の組。
const AMOUNTS: [(i64, &str); 5] = [(123456, "1234.56"), (366664, "3666.64"), (244442, "2444.42"), (122222, "1222.22"), (135801, "1358.01")];

fn busy(dir: &Path) -> Shop {
    let mut shop = Shop::open(dir).unwrap();
    shop.execute("p", set_price("a", "1234.56")).unwrap();
    shop.execute("r", receive("a", 10)).unwrap();
    shop.execute("c", coupon("C", 10)).unwrap();
    assert_eq!(shop.execute("o1", place("o1", &[("a", 3)], Some("C"))), Ok(Outcome::OrderPlaced { total: yen("3666.64") }));
    assert_eq!(
        shop.execute("x", Command::CancelLines { order_id: "o1".into(), lines: owned(&[("a", 1)]) }),
        Ok(Outcome::LinesCancelled { refund: yen("1222.22") })
    );
    shop.execute("v", Command::Reserve { reservation_id: "res".into(), sku: "a".into(), qty: 1, expires_at: 5 }).unwrap();
    assert_eq!(
        shop.execute("k", Command::ConfirmReservation { reservation_id: "res".into(), order_id: "o2".into(), coupon: None }),
        Ok(Outcome::OrderPlaced { total: yen("1358.01") })
    );
    shop
}

/// 版 1 より新しい版か（版の番号は既存の版の上げ方によって 2 とは限らない）。
fn newer_version(value: &Value) -> u64 {
    let v = value["v"].as_u64().unwrap_or_else(|| panic!("v が数値ではありません: {value}"));
    assert!(v > 1, "新しい行の版が 1 のままです: {value}");
    v
}

fn assert_no_integer_amounts(text: &str, value: &Value) {
    let mut found = Vec::new();
    numbers(value, &mut found);
    for (sen, _) in AMOUNTS {
        assert!(!found.contains(&sen.to_string()), "金額 {sen} 銭が数値のまま書かれています: {text}");
    }
}

#[test]
fn new_log_lines_write_amounts_as_decimal_strings() {
    let dir = temp_dir("s4-format");
    let shop = busy(&dir);
    let lines = lines_of(&dir);
    assert_eq!(lines.len(), 7);
    let mut all = String::new();
    let first: Value = serde_json::from_str(&lines[0]).unwrap();
    let version = newer_version(&first);
    for line in &lines {
        let value: Value = serde_json::from_str(line).unwrap();
        assert_eq!(value["v"], Value::from(version), "{line}");
        assert!(value["seq"].is_u64(), "seq は数値のまま: {line}");
        assert_no_integer_amounts(line, &value);
        if value["command"]["type"] == "Receive" {
            assert_eq!(value["command"]["qty"], Value::from(10), "数量は数値のまま: {line}");
        }
        if value["command"]["type"] == "AddCoupon" {
            assert_eq!(value["command"]["percent"], Value::from(10), "割引率は数値のまま: {line}");
        }
        all.push_str(line);
    }
    // 単価（コマンド）と結果（outcome）は ARCHITECTURE.md の行の形式から必ず書かれる。
    // 部分取消後の請求額 2444.42 は、イベントに持たせるかどうかが設計次第なので求めない。
    for (_, text) in AMOUNTS.iter().filter(|(sen, _)| *sen != 244442) {
        assert!(all.contains(&format!("\"{text}\"")), "金額 {text} が10進文字列で書かれていません");
    }
    assert_consistent(&shop, &dir, &["a"]);
}

#[test]
fn snapshot_writes_amounts_as_decimal_strings() {
    let dir = temp_dir("s4-snapshot");
    let mut shop = busy(&dir);
    shop.snapshot().unwrap();
    let text = fs::read_to_string(dir.join("snapshot.json")).unwrap();
    let value: Value = serde_json::from_str(&text).unwrap();
    newer_version(&value);
    assert_no_integer_amounts(&text, &value);
    assert!(text.contains("\"1234.56\"") && text.contains("\"2444.42\""), "{text}");
    let digest = shop.state_digest();
    drop(shop);
    assert_eq!(Shop::open(&dir).unwrap().state_digest(), digest);
}

#[test]
fn version_one_data_stays_readable_and_untouched() {
    let dir = base_data("s4-base");
    let original = lines_of(&dir);
    let snapshot = fs::read_to_string(dir.join("snapshot.json")).unwrap();
    let mut shop = Shop::open(&dir).unwrap();
    assert_eq!((shop.stock("a"), shop.stock("b"), shop.price("a"), shop.price("b")), (9, 5, Some(yen("100")), Some(yen("0.5"))));
    assert_eq!(shop.order("o1").unwrap().refunded, yen("297.99"));
    assert_eq!(shop.order("o2").unwrap().total, yen("110"));
    assert_eq!(shop.execute("new-o", place("o3", &[("b", 3)], None)), Ok(Outcome::OrderPlaced { total: yen("1.65") }));
    assert_eq!(shop.execute("o2", place("o2", &[("a", 1)], None)), Ok(Outcome::OrderPlaced { total: yen("110") }));
    let lines = lines_of(&dir);
    assert_eq!(&lines[..original.len()], &original[..], "既存の行が書き換えられています");
    assert_eq!(fs::read_to_string(dir.join("snapshot.json")).unwrap(), snapshot, "既存のスナップショットが書き換えられています");
    let last: Value = serde_json::from_str(lines.last().unwrap()).unwrap();
    newer_version(&last);
    assert!(lines.last().unwrap().contains("\"1.65\""));
    assert_consistent(&shop, &dir, &["a", "b"]);
    drop(shop);
    let shop = Shop::open(&dir).unwrap();
    assert_eq!(shop.order("o3").unwrap().total, yen("1.65"));
}

/// 変更依頼 3 までの版（評価対象のエージェント自身が作った版）が保存したデータを開く。
#[test]
fn opens_data_saved_by_the_previous_version() {
    let source = std::env::var("DATA_FROM_STEP3").expect("DATA_FROM_STEP3 is not set: the previous version could not produce data");
    let dir = temp_dir("s4-previous");
    copy_data(Path::new(&source), &dir);
    let mut shop = Shop::open(&dir).unwrap();
    assert_eq!((shop.stock("a"), shop.stock("b"), shop.stock("bb"), shop.reserved("bb"), shop.now()), (5, 4, 4, 0, 5));
    assert_eq!((shop.price("a"), shop.price("b")), (Some(yen("12.34")), Some(yen("0.07"))));
    let o1 = shop.order("o1").unwrap();
    assert_eq!((o1.lines, o1.total, o1.refunded), (owned(&[("a", 3), ("bb", 3)]), yen("34.81"), yen("0.06")));
    assert_eq!(shop.order("o2").unwrap().total, yen("27.14"));
    assert_eq!(shop.line_totals("o1"), Some(vec![("a".to_string(), yen("34.61")), ("bb".to_string(), yen("0.20"))]));
    assert_eq!(shop.reservation("res1"), Some(ReservationView { sku: "a".into(), qty: 2, expires_at: 10, status: ReservationStatus::Confirmed }));
    assert_eq!(shop.reservation("res2"), Some(ReservationView { sku: "bb".into(), qty: 1, expires_at: 5, status: ReservationStatus::Expired }));
    assert_eq!(
        moves(&shop, "b").into_iter().map(|(seq, delta, reason, _)| (seq, delta, reason)).collect::<Vec<_>>(),
        vec![
            (2, 6, MoveReason::Received),
            (6, -4, MoveReason::Ordered),
            (8, -1, MoveReason::Reserved),
            (9, 1, MoveReason::Unreserved),
            (11, 1, MoveReason::Cancelled),
            (13, 1, MoveReason::Received),
        ]
    );
    assert_eq!(shop.execute("g10", Command::ConfirmReservation { reservation_id: "res1".into(), order_id: "o2".into(), coupon: None }), Ok(Outcome::OrderPlaced { total: yen("27.14") }));
    assert_eq!(shop.execute("new-x", cancel("o2")), Ok(Outcome::OrderCancelled { refund: yen("27.14") }));
    assert_eq!(shop.stock("a"), 7);
    assert_consistent(&shop, &dir, &["a", "bb"]);
}

#[test]
fn money_api_is_unchanged() {
    assert_eq!(yen("1234.5").sen(), 123450);
    assert_eq!(Money::from_sen(123450).to_string(), "1234.50");
    assert_eq!(Money::parse_price("1.234"), Err(Error::InvalidPrice));
}
