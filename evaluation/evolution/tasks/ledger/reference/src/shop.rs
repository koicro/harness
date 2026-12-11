use std::path::Path;

use crate::command::{Command, Outcome};
use crate::decide::decide;
use crate::error::Error;
use crate::event::{Batch, FORMAT_VERSION};
use crate::money::Money;
#[cfg(feature = "level1")]
use crate::state::ReservationView;
use crate::state::{OrderView, State, StockMove};
use crate::store::{LockMode, Store};

pub struct Shop {
    store: Store,
    state: State,
}

impl Shop {
    pub fn open(dir: impl AsRef<Path>) -> Result<Shop, Error> {
        Shop::open_with(dir.as_ref(), LockMode::Shared)
    }

    fn open_with(dir: &Path, mode: LockMode) -> Result<Shop, Error> {
        let loaded = Store::open(dir, mode)?;
        let mut state = match loaded.snapshot {
            Some(snapshot) if snapshot.state.seq == snapshot.seq => snapshot.state,
            Some(_) => return Err(Error::Corrupt("スナップショットの seq が状態と一致しません".to_string())),
            None => State::default(),
        };
        let last_logged = loaded.batches.last().map_or(0, |batch| batch.seq);
        if last_logged < state.seq {
            return Err(Error::Corrupt("スナップショットがログより新しい".to_string()));
        }
        let start = state.seq;
        for batch in loaded.batches.iter().filter(|batch| batch.seq > start) {
            if batch.seq != state.seq + 1 {
                return Err(Error::Corrupt(format!("seq が連続していません: {} の次が {}", state.seq, batch.seq)));
            }
            state.apply(batch);
        }
        Ok(Shop { store: loaded.store, state })
    }

    pub fn execute(&mut self, request_id: &str, command: Command) -> Result<Outcome, Error> {
        if request_id.is_empty() {
            return Err(Error::InvalidRequestId);
        }
        if let Some(record) = self.state.requests.get(request_id) {
            return if record.command == command { Ok(record.outcome.clone()) } else { Err(Error::RequestConflict) };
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

    pub fn snapshot(&mut self) -> Result<(), Error> {
        self.store.write_snapshot(&self.state)
    }

    pub fn stock(&self, sku: &str) -> u64 {
        self.state.stock(sku)
    }

    pub fn price(&self, sku: &str) -> Option<Money> {
        self.state.prices.get(self.state.resolve(sku)).copied()
    }

    pub fn order(&self, order_id: &str) -> Option<OrderView> {
        self.state.order_view(order_id)
    }

    pub fn history(&self, sku: &str) -> Vec<StockMove> {
        self.state.history.get(self.state.resolve(sku)).cloned().unwrap_or_default()
    }

    pub fn last_seq(&self) -> u64 {
        self.state.seq
    }

    pub fn state_digest(&self) -> String {
        serde_json::to_string(&self.state).expect("状態は常に JSON にできる")
    }

    #[cfg(feature = "level1")]
    pub fn reserved(&self, sku: &str) -> u64 {
        self.state.reserved(sku)
    }

    #[cfg(feature = "level1")]
    pub fn now(&self) -> u64 {
        self.state.now
    }

    #[cfg(feature = "level1")]
    pub fn reservation(&self, reservation_id: &str) -> Option<ReservationView> {
        self.state.reservation_view(reservation_id)
    }

    #[cfg(feature = "level2")]
    pub fn line_totals(&self, order_id: &str) -> Option<Vec<(String, Money)>> {
        self.state.line_totals(order_id)
    }
}

#[cfg(feature = "level5")]
#[derive(Clone)]
pub struct SharedShop {
    inner: std::sync::Arc<std::sync::Mutex<Shop>>,
}

#[cfg(feature = "level5")]
impl SharedShop {
    pub fn open(dir: impl AsRef<Path>) -> Result<SharedShop, Error> {
        let shop = Shop::open_with(dir.as_ref(), LockMode::Exclusive)?;
        Ok(SharedShop { inner: std::sync::Arc::new(std::sync::Mutex::new(shop)) })
    }

    fn lock(&self) -> std::sync::MutexGuard<'_, Shop> {
        self.inner.lock().unwrap_or_else(std::sync::PoisonError::into_inner)
    }

    pub fn execute(&self, request_id: &str, command: Command) -> Result<Outcome, Error> {
        self.lock().execute(request_id, command)
    }

    pub fn snapshot(&self) -> Result<(), Error> {
        self.lock().snapshot()
    }

    pub fn read<R>(&self, f: impl FnOnce(&Shop) -> R) -> R {
        f(&self.lock())
    }
}
