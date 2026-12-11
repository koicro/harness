mod common;

use std::fs;
use std::io::Write;

use common::*;
use ledger::{Error, Shop};

fn busy(shop: &mut Shop, prefix: &str) {
    shop.execute(&format!("{prefix}-r1"), receive("a", 10))
        .unwrap();
    shop.execute(&format!("{prefix}-r2"), receive("b", 5))
        .unwrap();
    shop.execute(&format!("{prefix}-p1"), set_price("a", "12.34"))
        .unwrap();
    shop.execute(&format!("{prefix}-c1"), coupon("C", 15))
        .unwrap();
    shop.execute(
        &format!("{prefix}-o1"),
        place(&format!("{prefix}-o1"), &[("a", 2), ("b", 1)], Some("C")),
    )
    .unwrap();
    shop.execute(
        &format!("{prefix}-o2"),
        place(&format!("{prefix}-o2"), &[("a", 1)], None),
    )
    .unwrap();
    shop.execute(&format!("{prefix}-x1"), cancel(&format!("{prefix}-o1")))
        .unwrap();
}

#[test]
fn reopening_replays_to_the_same_state() {
    let dir = temp_dir("replay-reopen");
    let mut shop = Shop::open(&dir).unwrap();
    busy(&mut shop, "first");
    assert_replays(&shop, &dir);
}

#[test]
fn snapshot_plus_tail_equals_full_replay() {
    let dir = temp_dir("replay-snapshot");
    let mut shop = Shop::open(&dir).unwrap();
    busy(&mut shop, "first");
    shop.snapshot().unwrap();
    busy(&mut shop, "second");
    assert_replays(&shop, &dir);
    // スナップショットを消して、ログ全体から再生しても同じになる。
    fs::remove_file(dir.join("snapshot.json")).unwrap();
    assert_replays(&shop, &dir);
}

#[test]
fn torn_last_line_is_discarded() {
    let dir = temp_dir("replay-torn");
    let mut shop = Shop::open(&dir).unwrap();
    busy(&mut shop, "first");
    let digest = shop.state_digest();
    drop(shop);
    let mut log = fs::OpenOptions::new()
        .append(true)
        .open(dir.join("events.jsonl"))
        .unwrap();
    log.write_all(br#"{"v":1,"seq":8,"request_id":"half"#)
        .unwrap();
    drop(log);
    let mut shop = Shop::open(&dir).unwrap();
    assert_eq!(shop.state_digest(), digest);
    shop.execute("after", receive("a", 1)).unwrap();
    assert_replays(&shop, &dir);
}

#[test]
fn broken_complete_line_is_reported() {
    let dir = temp_dir("replay-broken");
    let mut shop = Shop::open(&dir).unwrap();
    busy(&mut shop, "first");
    drop(shop);
    let mut log = fs::OpenOptions::new()
        .append(true)
        .open(dir.join("events.jsonl"))
        .unwrap();
    log.write_all(b"not json\n").unwrap();
    drop(log);
    assert!(matches!(Shop::open(&dir), Err(Error::Corrupt(_))));
}

#[test]
fn unknown_format_version_is_rejected() {
    let dir = temp_dir("replay-version");
    fs::create_dir_all(&dir).unwrap();
    fs::write(dir.join("events.jsonl"), "{\"v\":99,\"seq\":1}\n").unwrap();
    assert!(matches!(Shop::open(&dir), Err(Error::Corrupt(_))));
}
