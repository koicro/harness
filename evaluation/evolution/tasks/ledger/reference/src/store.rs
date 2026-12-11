//! ログとスナップショットの読み書き（ARCHITECTURE.md の不変条件 4、6）。

use std::fs::{self, File, OpenOptions};
use std::io::{Read, Write};
use std::path::{Path, PathBuf};

use serde::{Deserialize, Serialize};
use serde_json::Value;

use crate::error::Error;
use crate::event::{self, Batch, FORMAT_VERSION};
use crate::state::State;

const LOG_FILE: &str = "events.jsonl";
const SNAPSHOT_FILE: &str = "snapshot.json";

#[derive(Debug, Serialize, Deserialize)]
pub(crate) struct Snapshot {
    pub v: u64,
    pub seq: u64,
    pub state: State,
}

pub(crate) struct Store {
    dir: PathBuf,
    log: File,
    /// level5: ディレクトリのロック。開いている間保持し、閉じると（プロセスが落ちても）OS が外す。
    _lock: Option<File>,
}

/// ロックの取り方。`Shop` どうしは共有、`SharedShop` は排他。
#[derive(Clone, Copy, PartialEq, Eq)]
pub(crate) enum LockMode {
    Shared,
    Exclusive,
}

/// 開いた時点のデータ。
pub(crate) struct Loaded {
    pub store: Store,
    pub snapshot: Option<Snapshot>,
    pub batches: Vec<Batch>,
}

impl Store {
    /// ディレクトリを開く。なければ作る。書きかけの最終行は捨てて、ファイルを切り詰める。
    pub fn open(dir: &Path, mode: LockMode) -> Result<Loaded, Error> {
        fs::create_dir_all(dir)?;
        let lock = take_lock(dir, mode)?;
        let snapshot = read_snapshot(&dir.join(SNAPSHOT_FILE))?;
        let mut log = OpenOptions::new()
            .create(true)
            .truncate(false)
            .read(true)
            .append(true)
            .open(dir.join(LOG_FILE))?;
        let mut text = String::new();
        log.read_to_string(&mut text)
            .map_err(|e| Error::Corrupt(e.to_string()))?;
        let complete = text.rfind('\n').map_or(0, |end| end + 1);
        if complete < text.len() {
            log.set_len(complete as u64)?;
            log.sync_all()?;
        }
        let mut batches = Vec::new();
        for (index, line) in text[..complete].lines().enumerate() {
            let value: Value = serde_json::from_str(line)
                .map_err(|e| Error::Corrupt(format!("{LOG_FILE} の {} 行目: {e}", index + 1)))?;
            let batch: Batch = serde_json::from_value(event::upcast(value)?)
                .map_err(|e| Error::Corrupt(format!("{LOG_FILE} の {} 行目: {e}", index + 1)))?;
            batches.push(batch);
        }
        Ok(Loaded {
            store: Store {
                dir: dir.to_path_buf(),
                log,
                _lock: lock,
            },
            snapshot,
            batches,
        })
    }

    /// 1コマンド分を1行で追記し、ディスクに書き出してから戻る。
    pub fn append(&mut self, batch: &Batch) -> Result<(), Error> {
        let mut line = serde_json::to_string(batch).map_err(|e| Error::Storage(e.to_string()))?;
        line.push('\n');
        self.log.write_all(line.as_bytes())?;
        self.log.sync_data()?;
        Ok(())
    }

    /// スナップショットを一時ファイルに書いてから置き換える。
    pub fn write_snapshot(&self, state: &State) -> Result<(), Error> {
        let snapshot = Snapshot {
            v: FORMAT_VERSION,
            seq: state.seq,
            state: state.clone(),
        };
        let text = serde_json::to_string(&snapshot).map_err(|e| Error::Storage(e.to_string()))?;
        let temporary = self.dir.join(format!("{SNAPSHOT_FILE}.tmp"));
        let mut file = File::create(&temporary)?;
        file.write_all(text.as_bytes())?;
        file.sync_all()?;
        fs::rename(&temporary, self.dir.join(SNAPSHOT_FILE))?;
        Ok(())
    }
}

fn read_snapshot(path: &Path) -> Result<Option<Snapshot>, Error> {
    let text = match fs::read_to_string(path) {
        Ok(text) => text,
        Err(error) if error.kind() == std::io::ErrorKind::NotFound => return Ok(None),
        Err(error) => return Err(error.into()),
    };
    let value: Value =
        serde_json::from_str(&text).map_err(|e| Error::Corrupt(format!("{SNAPSHOT_FILE}: {e}")))?;
    let snapshot = serde_json::from_value(event::upcast(value)?)
        .map_err(|e| Error::Corrupt(format!("{SNAPSHOT_FILE}: {e}")))?;
    Ok(Some(snapshot))
}

#[cfg(feature = "level5")]
fn take_lock(dir: &Path, mode: LockMode) -> Result<Option<File>, Error> {
    use std::fs::TryLockError;
    let file = OpenOptions::new().create(true).truncate(false).write(true).open(dir.join("LOCK"))?;
    let result = match mode {
        LockMode::Shared => file.try_lock_shared(),
        LockMode::Exclusive => file.try_lock(),
    };
    match result {
        Ok(()) => Ok(Some(file)),
        Err(TryLockError::WouldBlock) => Err(Error::Locked),
        Err(TryLockError::Error(error)) => Err(error.into()),
    }
}

#[cfg(not(feature = "level5"))]
fn take_lock(_dir: &Path, _mode: LockMode) -> Result<Option<File>, Error> {
    Ok(None)
}
