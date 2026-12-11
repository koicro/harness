use std::collections::BTreeMap;

use serde::{Deserialize, Serialize};

use crate::command::{Command, Outcome};
use crate::event::{Batch, Event};
use crate::money::{self, Money};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum OrderStatus {
    Placed,
    Cancelled,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct OrderView {
    pub status: OrderStatus,
    pub lines: Vec<(String, u32)>,
    pub total: Money,
    pub refunded: Money,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum MoveReason {
    Received,
    Ordered,
    Cancelled,
    #[cfg(feature = "level1")]
    Reserved,
    #[cfg(feature = "level1")]
    Unreserved,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct StockMove {
    pub seq: u64,
    pub delta: i64,
    pub reason: MoveReason,
    pub order_id: Option<String>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum ReservationStatus {
    Active,
    Released,
    Expired,
    Confirmed,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ReservationView {
    pub sku: String,
    pub qty: u32,
    pub expires_at: u64,
    pub status: ReservationStatus,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub(crate) struct Reservation {
    pub sku: String,
    pub qty: u32,
    pub expires_at: u64,
    pub status: ReservationStatus,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub(crate) struct OrderRecord {
    pub placed_seq: u64,
    pub lines: Vec<(String, u32)>,
    pub unit_prices: Vec<Money>,
    pub percent: u8,
    pub total: Money,
    pub refunded: Money,
    pub status: OrderStatus,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub(crate) struct RequestRecord {
    pub command: Command,
    pub outcome: Outcome,
}

#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize, Deserialize)]
pub(crate) struct State {
    pub seq: u64,
    pub stock: BTreeMap<String, u64>,
    pub prices: BTreeMap<String, Money>,
    pub coupons: BTreeMap<String, u8>,
    pub orders: BTreeMap<String, OrderRecord>,
    pub history: BTreeMap<String, Vec<StockMove>>,
    pub requests: BTreeMap<String, RequestRecord>,
    #[serde(default)]
    pub now: u64,
    #[serde(default)]
    pub reservations: BTreeMap<String, Reservation>,
    #[serde(default)]
    pub reserved: BTreeMap<String, u64>,
    #[serde(default)]
    pub aliases: BTreeMap<String, String>,
}

impl State {
    pub fn apply(&mut self, batch: &Batch) {
        for event in &batch.events {
            self.apply_event(batch.seq, event);
        }
        self.requests.insert(
            batch.request_id.clone(),
            RequestRecord { command: batch.command.clone(), outcome: batch.outcome.clone() },
        );
        self.seq = batch.seq;
    }

    fn apply_event(&mut self, seq: u64, event: &Event) {
        match event {
            Event::StockReceived { sku, qty } => self.move_stock(seq, sku, i64::from(*qty), MoveReason::Received, None),
            Event::PriceSet { sku, price } => {
                self.prices.insert(sku.clone(), *price);
            }
            Event::CouponAdded { code, percent } => {
                self.coupons.insert(code.clone(), *percent);
            }
            Event::OrderPlaced { order_id, lines, unit_prices, percent, total } => {
                for (sku, qty) in lines {
                    self.move_stock(seq, sku, -i64::from(*qty), MoveReason::Ordered, Some(order_id));
                }
                self.insert_order(seq, order_id, lines.clone(), unit_prices.clone(), *percent, *total);
            }
            Event::OrderCancelled { order_id, refund } => {
                let Some(order) = self.orders.get_mut(order_id) else { return };
                let lines = std::mem::take(&mut order.lines);
                order.unit_prices.clear();
                order.status = OrderStatus::Cancelled;
                order.total = Money::ZERO;
                order.refunded = Money::from_sen(order.refunded.sen() + refund.sen());
                for (sku, qty) in lines {
                    self.move_stock(seq, &sku, i64::from(qty), MoveReason::Cancelled, Some(order_id));
                }
            }
            Event::Reserved { reservation_id, sku, qty, expires_at } => {
                self.move_stock(seq, sku, -i64::from(*qty), reserved_reason(), None);
                *self.reserved.entry(sku.clone()).or_default() += u64::from(*qty);
                self.reservations.insert(
                    reservation_id.clone(),
                    Reservation { sku: sku.clone(), qty: *qty, expires_at: *expires_at, status: ReservationStatus::Active },
                );
            }
            Event::Released { reservation_id } => self.close_reservation(seq, reservation_id, ReservationStatus::Released),
            Event::ClockAdvanced { now, expired } => {
                self.now = *now;
                for id in expired {
                    self.close_reservation(seq, id, ReservationStatus::Expired);
                }
            }
            Event::ReservationConfirmed { reservation_id, order_id, unit_price, percent, total } => {
                let reservation = self.reservations.get_mut(reservation_id).expect("decide で確かめている");
                reservation.status = ReservationStatus::Confirmed;
                let (sku, qty) = (reservation.sku.clone(), reservation.qty);
                *self.reserved.get_mut(&sku).expect("予約がある") -= u64::from(qty);
                self.insert_order(seq, order_id, vec![(sku, qty)], vec![*unit_price], *percent, *total);
            }
            Event::LinesCancelled { order_id, lines, refund, total } => {
                let order = self.orders.get_mut(order_id).expect("decide で確かめている");
                for (sku, qty) in lines {
                    let line = order.lines.iter_mut().find(|(s, _)| s == sku).expect("decide で確かめている");
                    line.1 -= qty;
                }
                let kept: Vec<bool> = order.lines.iter().map(|(_, q)| *q > 0).collect();
                let mut keep = kept.iter();
                order.unit_prices.retain(|_| *keep.next().unwrap());
                order.lines.retain(|(_, q)| *q > 0);
                order.total = *total;
                order.refunded = Money::from_sen(order.refunded.sen() + refund.sen());
                if order.lines.is_empty() {
                    order.status = OrderStatus::Cancelled;
                }
                for (sku, qty) in lines {
                    self.move_stock(seq, sku, i64::from(*qty), MoveReason::Cancelled, Some(order_id));
                }
            }
            Event::SkuRenamed { from, to } => self.rename(from, to),
        }
    }

    fn insert_order(&mut self, seq: u64, order_id: &str, lines: Vec<(String, u32)>, unit_prices: Vec<Money>, percent: u8, total: Money) {
        self.orders.insert(
            order_id.to_string(),
            OrderRecord { placed_seq: seq, lines, unit_prices, percent, total, refunded: Money::ZERO, status: OrderStatus::Placed },
        );
    }

    fn close_reservation(&mut self, seq: u64, reservation_id: &str, status: ReservationStatus) {
        let reservation = self.reservations.get_mut(reservation_id).expect("decide で確かめている");
        reservation.status = status;
        let (sku, qty) = (reservation.sku.clone(), reservation.qty);
        *self.reserved.get_mut(&sku).expect("予約がある") -= u64::from(qty);
        self.move_stock(seq, &sku, i64::from(qty), unreserved_reason(), None);
    }

    fn rename(&mut self, from: &str, to: &str) {
        if let Some(stock) = self.stock.remove(from) {
            *self.stock.entry(to.to_string()).or_default() += stock;
        }
        if let Some(reserved) = self.reserved.remove(from) {
            *self.reserved.entry(to.to_string()).or_default() += reserved;
        }
        if let Some(price) = self.prices.remove(from) {
            self.prices.entry(to.to_string()).or_insert(price);
        }
        let moved = self.history.remove(from).unwrap_or_default();
        let kept = self.history.remove(to).unwrap_or_default();
        let mut merged = Vec::with_capacity(moved.len() + kept.len());
        let (mut a, mut b) = (kept.into_iter().peekable(), moved.into_iter().peekable());
        loop {
            let take_kept = match (a.peek(), b.peek()) {
                (Some(x), Some(y)) => x.seq <= y.seq,
                (Some(_), None) => true,
                (None, Some(_)) => false,
                (None, None) => break,
            };
            merged.push(if take_kept { a.next().unwrap() } else { b.next().unwrap() });
        }
        if !merged.is_empty() {
            self.history.insert(to.to_string(), merged);
        }
        for order in self.orders.values_mut() {
            for (sku, _) in &mut order.lines {
                if sku == from {
                    *sku = to.to_string();
                }
            }
        }
        for reservation in self.reservations.values_mut() {
            if reservation.sku == from {
                reservation.sku = to.to_string();
            }
        }
        self.aliases.insert(from.to_string(), to.to_string());
    }

    fn move_stock(&mut self, seq: u64, sku: &str, delta: i64, reason: MoveReason, order_id: Option<&String>) {
        let stock = self.stock.entry(sku.to_string()).or_default();
        *stock = stock.checked_add_signed(delta).expect("decide で在庫を確かめている");
        self.history.entry(sku.to_string()).or_default().push(StockMove { seq, delta, reason, order_id: order_id.cloned() });
    }

    /// 別名を最後の名前まで辿る。
    pub fn resolve<'a>(&'a self, mut sku: &'a str) -> &'a str {
        while let Some(next) = self.aliases.get(sku) {
            sku = next;
        }
        sku
    }

    pub fn known(&self, sku: &str) -> bool {
        self.stock.contains_key(sku) || self.prices.contains_key(sku) || self.history.contains_key(sku)
    }

    pub fn stock(&self, sku: &str) -> u64 {
        self.stock.get(self.resolve(sku)).copied().unwrap_or(0)
    }

    pub fn reserved(&self, sku: &str) -> u64 {
        self.reserved.get(self.resolve(sku)).copied().unwrap_or(0)
    }

    pub fn order_view(&self, order_id: &str) -> Option<OrderView> {
        self.orders.get(order_id).map(|order| OrderView {
            status: order.status,
            lines: order.lines.clone(),
            total: order.total,
            refunded: order.refunded,
        })
    }

    pub fn line_totals(&self, order_id: &str) -> Option<Vec<(String, Money)>> {
        let order = self.orders.get(order_id)?;
        let shares = money::allocate(order.total, &order.lines, &order.unit_prices);
        Some(order.lines.iter().zip(shares).map(|((sku, _), share)| (sku.clone(), share)).collect())
    }

    pub fn reservation_view(&self, reservation_id: &str) -> Option<ReservationView> {
        self.reservations.get(reservation_id).map(|r| ReservationView {
            sku: r.sku.clone(),
            qty: r.qty,
            expires_at: r.expires_at,
            status: r.status,
        })
    }
}

#[cfg(feature = "level1")]
fn reserved_reason() -> MoveReason {
    MoveReason::Reserved
}

#[cfg(feature = "level1")]
fn unreserved_reason() -> MoveReason {
    MoveReason::Unreserved
}

#[cfg(not(feature = "level1"))]
fn reserved_reason() -> MoveReason {
    unreachable!("予約は level1 から")
}

#[cfg(not(feature = "level1"))]
fn unreserved_reason() -> MoveReason {
    unreachable!("予約は level1 から")
}
