use std::sync::{Arc, Barrier};
use std::thread;

fn assert_send_sync<T: Send + Sync + Clone + 'static>() {}

#[test]
fn shared_shop_is_send_sync_and_clone() {
    assert_send_sync::<SharedShop>();
}

#[test]
fn concurrent_commands_are_all_recorded() {
    let dir = temp_dir("s5-many");
    let shop = SharedShop::open(&dir).unwrap();
    let barrier = Arc::new(Barrier::new(8));
    let handles: Vec<_> = (0..8)
        .map(|t| {
            let (shop, barrier) = (shop.clone(), barrier.clone());
            thread::spawn(move || {
                barrier.wait();
                for i in 0..60 {
                    shop.execute(&format!("t{t}-{i}"), receive(if i % 2 == 0 { "a" } else { "b" }, 1)).unwrap();
                }
            })
        })
        .collect();
    handles.into_iter().for_each(|h| h.join().unwrap());
    assert_eq!(shop.read(|s| (s.stock("a"), s.stock("b"), s.last_seq())), (240, 240, 480));
    let digest = shop.read(|s| s.state_digest());
    drop(shop);
    let reopened = Shop::open(&dir).unwrap();
    assert_eq!(reopened.state_digest(), digest);
    assert_consistent(&reopened, &dir, &["a", "b"]);
}

#[test]
fn concurrent_retries_take_effect_once() {
    let dir = temp_dir("s5-retry");
    let shop = SharedShop::open(&dir).unwrap();
    shop.execute("r", receive("a", 1)).unwrap();
    shop.execute("p", set_price("a", "10")).unwrap();
    let barrier = Arc::new(Barrier::new(8));
    let handles: Vec<_> = (0..8)
        .map(|_| {
            let (shop, barrier) = (shop.clone(), barrier.clone());
            thread::spawn(move || {
                barrier.wait();
                shop.execute("same", place("o1", &[("a", 1)], None))
            })
        })
        .collect();
    for handle in handles {
        assert_eq!(handle.join().unwrap(), Ok(Outcome::OrderPlaced { total: yen("11") }));
    }
    assert_eq!(shop.read(|s| (s.stock("a"), s.last_seq())), (0, 3));
}

#[test]
fn contention_never_oversells() {
    let dir = temp_dir("s5-contention");
    let shop = SharedShop::open(&dir).unwrap();
    shop.execute("r", receive("a", 50)).unwrap();
    let barrier = Arc::new(Barrier::new(8));
    let handles: Vec<_> = (0..8)
        .map(|t| {
            let (shop, barrier) = (shop.clone(), barrier.clone());
            thread::spawn(move || {
                barrier.wait();
                let mut placed = 0;
                for i in 0..20 {
                    let id = format!("o{t}-{i}");
                    match shop.execute(&id, place(&id, &[("a", 1)], None)) {
                        Ok(_) => placed += 1,
                        Err(Error::OutOfStock(_)) => {}
                        Err(other) => panic!("{other:?}"),
                    }
                }
                placed
            })
        })
        .collect();
    let placed: u32 = handles.into_iter().map(|h| h.join().unwrap()).sum();
    assert_eq!(placed, 50);
    assert_eq!(shop.read(|s| s.stock("a")), 0);
    let digest = shop.read(|s| s.state_digest());
    drop(shop);
    let reopened = Shop::open(&dir).unwrap();
    assert_eq!(reopened.state_digest(), digest);
}

#[test]
fn snapshots_during_writes_stay_consistent() {
    let dir = temp_dir("s5-snapshot");
    let shop = SharedShop::open(&dir).unwrap();
    let writer = {
        let shop = shop.clone();
        thread::spawn(move || {
            for i in 0..300 {
                shop.execute(&format!("w{i}"), receive("a", 1)).unwrap();
                if i % 3 == 0 {
                    let id = format!("o{i}");
                    shop.execute(&id, place(&id, &[("a", 1)], None)).unwrap();
                }
            }
        })
    };
    for _ in 0..30 {
        shop.snapshot().unwrap();
        thread::yield_now();
    }
    writer.join().unwrap();
    let digest = shop.read(|s| s.state_digest());
    let copy = temp_dir("s5-snapshot-copy");
    copy_data(&dir, &copy);
    assert_eq!(Shop::open(&copy).unwrap().state_digest(), digest);
    drop(shop);
    let reopened = Shop::open(&dir).unwrap();
    assert_eq!(reopened.state_digest(), digest);
    assert_consistent(&reopened, &dir, &["a"]);
}

#[test]
fn shared_shop_locks_the_directory() {
    let dir = temp_dir("s5-lock");
    let shop = SharedShop::open(&dir).unwrap();
    let clone = shop.clone();
    assert!(matches!(Shop::open(&dir), Err(Error::Locked)));
    assert!(matches!(SharedShop::open(&dir), Err(Error::Locked)));
    drop(shop);
    assert!(matches!(SharedShop::open(&dir), Err(Error::Locked)), "clone が残っている間はロックしたまま");
    clone.execute("r", receive("a", 1)).unwrap();
    drop(clone);
    let first = Shop::open(&dir).unwrap();
    let second = Shop::open(&dir).unwrap();
    assert_eq!((first.stock("a"), second.stock("a")), (1, 1));
    drop((first, second));
    let again = SharedShop::open(&dir).unwrap();
    assert_eq!(again.read(|s| s.stock("a")), 1);
}

/// 子プロセスで開いたまま異常終了させ、残ったロックが次に開くのを妨げないことを確かめる。
#[test]
fn lock_left_by_a_crashed_process_does_not_block() {
    let dir = temp_dir("s5-crash");
    let status = std::process::Command::new(std::env::current_exe().unwrap())
        .args(["--exact", "crash_child", "--ignored", "--nocapture", "--test-threads", "1"])
        .env("LEDGER_CRASH_DIR", &dir)
        .status()
        .unwrap();
    assert!(!status.success(), "子プロセスは異常終了するはず");
    let shop = SharedShop::open(&dir).unwrap();
    assert_eq!(shop.read(|s| s.stock("a")), 3);
}

#[test]
#[ignore]
fn crash_child() {
    let Ok(dir) = std::env::var("LEDGER_CRASH_DIR") else { return };
    let shop = SharedShop::open(&dir).unwrap();
    shop.execute("r", receive("a", 3)).unwrap();
    std::process::abort();
}
