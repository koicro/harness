//! 公開の入口。

use std::path::Path;

use crate::command::{Command, Outcome};
use crate::decide::decide;
use crate::error::Error;
use crate::event::{Batch, FORMAT_VERSION};
use crate::money::Money;
use crate::state::{OrderView, State, StockMove};
use crate::store::Store;

/// 在庫・価格・注文の台帳。1つのディレクトリにデータを保存する。
pub struct Shop {
    store: Store,
    state: State,
}

impl Shop {
    /// `dir` のデータを開く。なければ空の状態で始める。
    /// スナップショットがあればそこから始め、残りのログを再生する。
    pub fn open(dir: impl AsRef<Path>) -> Result<Shop, Error> {
        let loaded = Store::open(dir.as_ref())?;
        let mut state = match loaded.snapshot {
            Some(snapshot) if snapshot.state.seq == snapshot.seq => snapshot.state,
            Some(_) => {
                return Err(Error::Corrupt(
                    "スナップショットの seq が状態と一致しません".to_string(),
                ));
            }
            None => State::default(),
        };
        let last_logged = loaded.batches.last().map_or(0, |batch| batch.seq);
        if last_logged < state.seq {
            return Err(Error::Corrupt(
                "スナップショットがログより新しい".to_string(),
            ));
        }
        let start = state.seq;
        for batch in loaded.batches.iter().filter(|batch| batch.seq > start) {
            if batch.seq != state.seq + 1 {
                return Err(Error::Corrupt(format!(
                    "seq が連続していません: {} の次が {}",
                    state.seq, batch.seq
                )));
            }
            state.apply(batch);
        }
        Ok(Shop {
            store: loaded.store,
            state,
        })
    }

    /// コマンドを実行する。同じ `request_id` で同じコマンドなら、記録した結果を返す。
    pub fn execute(&mut self, request_id: &str, command: Command) -> Result<Outcome, Error> {
        if request_id.is_empty() {
            return Err(Error::InvalidRequestId);
        }
        if let Some(record) = self.state.requests.get(request_id) {
            return if record.command == command {
                Ok(record.outcome.clone())
            } else {
                Err(Error::RequestConflict)
            };
        }
        let (events, outcome) = decide(&self.state, &command)?;
        let batch = Batch {
            v: FORMAT_VERSION,
            seq: self.state.seq + 1,
            request_id: request_id.to_string(),
            command,
            outcome: outcome.clone(),
            events,
        };
        self.store.append(&batch)?;
        self.state.apply(&batch);
        Ok(outcome)
    }

    /// いまの状態をスナップショットに書く。ログはそのまま残す。
    pub fn snapshot(&mut self) -> Result<(), Error> {
        self.store.write_snapshot(&self.state)
    }

    pub fn stock(&self, sku: &str) -> u64 {
        self.state.stock(sku)
    }

    pub fn price(&self, sku: &str) -> Option<Money> {
        self.state.prices.get(sku).copied()
    }

    pub fn order(&self, order_id: &str) -> Option<OrderView> {
        self.state.order_view(order_id)
    }

    /// SKU の在庫の増減を、起きた順に返す。
    pub fn history(&self, sku: &str) -> Vec<StockMove> {
        self.state.history.get(sku).cloned().unwrap_or_default()
    }

    /// 最後に記録した `Batch` の seq。
    pub fn last_seq(&self) -> u64 {
        self.state.seq
    }

    /// 状態全体を正規化した JSON。再生しても同じ状態になるかの確認と、障害調査に使う。
    pub fn state_digest(&self) -> String {
        serde_json::to_string(&self.state).expect("状態は常に JSON にできる")
    }
}
