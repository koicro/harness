mod common;

use common::*;
use ledger::{Error, Outcome, Shop};

#[test]
fn retry_returns_recorded_outcome_without_new_effect() {
    let dir = temp_dir("idem-retry");
    let mut shop = Shop::open(&dir).unwrap();
    shop.execute("r1", receive("a", 5)).unwrap();
    shop.execute("p1", set_price("a", "10")).unwrap();
    let first = shop.execute("o1", place("o1", &[("a", 2)], None)).unwrap();
    let seq = shop.last_seq();
    shop.execute("p2", set_price("a", "99")).unwrap();
    assert_eq!(
        shop.execute("o1", place("o1", &[("a", 2)], None)),
        Ok(first.clone())
    );
    assert_eq!(shop.execute("r1", receive("a", 5)), Ok(Outcome::Done));
    assert_eq!(shop.stock("a"), 3);
    assert_eq!(shop.last_seq(), seq + 1);
    drop(shop);
    let mut shop = Shop::open(&dir).unwrap();
    assert_eq!(
        shop.execute("o1", place("o1", &[("a", 2)], None)),
        Ok(first)
    );
    assert_eq!(shop.stock("a"), 3);
}

#[test]
fn same_request_id_with_other_command_conflicts() {
    let mut shop = Shop::open(temp_dir("idem-conflict")).unwrap();
    shop.execute("r1", receive("a", 5)).unwrap();
    assert_eq!(
        shop.execute("r1", receive("a", 6)),
        Err(Error::RequestConflict)
    );
    assert_eq!(shop.stock("a"), 5);
}

#[test]
fn failed_commands_can_be_retried() {
    let mut shop = Shop::open(temp_dir("idem-failed")).unwrap();
    assert_eq!(
        shop.execute("o1", place("o1", &[("a", 1)], None)),
        Err(Error::OutOfStock("a".into()))
    );
    shop.execute("r1", receive("a", 1)).unwrap();
    assert!(matches!(
        shop.execute("o1", place("o1", &[("a", 1)], None)),
        Ok(Outcome::OrderPlaced { .. })
    ));
}

#[test]
fn idempotency_survives_snapshot() {
    let dir = temp_dir("idem-snapshot");
    let mut shop = Shop::open(&dir).unwrap();
    shop.execute("r1", receive("a", 5)).unwrap();
    shop.snapshot().unwrap();
    drop(shop);
    let mut shop = Shop::open(&dir).unwrap();
    assert_eq!(shop.execute("r1", receive("a", 5)), Ok(Outcome::Done));
    assert_eq!(shop.stock("a"), 5);
}
