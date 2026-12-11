use std::collections::BTreeSet;

use crate::command::{Command, Outcome};
use crate::error::Error;
use crate::event::Event;
use crate::money::{self, Money};
#[cfg(feature = "level1")]
use crate::state::ReservationStatus;
use crate::state::{OrderStatus, State};

const PRICE_LIMIT_SEN: i64 = 100_000_000 * 100;

type Decision = Result<(Vec<Event>, Outcome), Error>;

pub(crate) fn decide(state: &State, command: &Command) -> Decision {
    match command {
        Command::Receive { sku, qty } => {
            if *qty == 0 {
                return Err(Error::InvalidQuantity);
            }
            Ok((vec![Event::StockReceived { sku: state.resolve(sku).to_string(), qty: *qty }], Outcome::Done))
        }
        Command::SetPrice { sku, price } => {
            if !(0..PRICE_LIMIT_SEN).contains(&price.sen()) {
                return Err(Error::InvalidPrice);
            }
            Ok((vec![Event::PriceSet { sku: state.resolve(sku).to_string(), price: *price }], Outcome::Done))
        }
        Command::AddCoupon { code, percent } => {
            if !(1..=100).contains(percent) {
                return Err(Error::InvalidPercent);
            }
            Ok((vec![Event::CouponAdded { code: code.clone(), percent: *percent }], Outcome::Done))
        }
        Command::PlaceOrder { order_id, lines, coupon } => place_order(state, order_id, lines, coupon.as_deref()),
        Command::CancelOrder { order_id } => {
            let order = state.orders.get(order_id).ok_or(Error::UnknownOrder)?;
            if order.status == OrderStatus::Cancelled {
                return Err(Error::AlreadyCancelled);
            }
            let refund = order.total;
            Ok((vec![Event::OrderCancelled { order_id: order_id.clone(), refund }], Outcome::OrderCancelled { refund }))
        }
        #[cfg(feature = "level1")]
        Command::Reserve { reservation_id, sku, qty, expires_at } => {
            let sku = state.resolve(sku);
            if *qty == 0 {
                return Err(Error::InvalidQuantity);
            }
            if state.reservations.contains_key(reservation_id) {
                return Err(Error::DuplicateReservation);
            }
            if *expires_at <= state.now {
                return Err(Error::InvalidExpiry);
            }
            if state.stock(sku) < u64::from(*qty) {
                return Err(Error::OutOfStock(sku.to_string()));
            }
            Ok((
                vec![Event::Reserved { reservation_id: reservation_id.clone(), sku: sku.to_string(), qty: *qty, expires_at: *expires_at }],
                Outcome::Done,
            ))
        }
        #[cfg(feature = "level1")]
        Command::Release { reservation_id } => {
            active_reservation(state, reservation_id)?;
            Ok((vec![Event::Released { reservation_id: reservation_id.clone() }], Outcome::Done))
        }
        #[cfg(feature = "level1")]
        Command::ConfirmReservation { reservation_id, order_id, coupon } => {
            let reservation = active_reservation(state, reservation_id)?;
            if state.orders.contains_key(order_id) {
                return Err(Error::DuplicateOrder);
            }
            let percent = coupon_percent(state, coupon.as_deref())?;
            let unit_price = state.prices.get(&reservation.sku).copied().unwrap_or(Money::ZERO);
            let total = money::charge(i128::from(unit_price.sen()) * i128::from(reservation.qty), percent)?;
            Ok((
                vec![Event::ReservationConfirmed {
                    reservation_id: reservation_id.clone(),
                    order_id: order_id.clone(),
                    unit_price,
                    percent,
                    total,
                }],
                Outcome::OrderPlaced { total },
            ))
        }
        #[cfg(feature = "level1")]
        Command::AdvanceClock { now } => {
            if *now < state.now {
                return Err(Error::ClockWentBackwards);
            }
            let mut expiring: Vec<(u64, &String)> = state
                .reservations
                .iter()
                .filter(|(_, r)| r.status == ReservationStatus::Active && r.expires_at <= *now)
                .map(|(id, r)| (r.expires_at, id))
                .collect();
            expiring.sort();
            let expired: Vec<String> = expiring.into_iter().map(|(_, id)| id.clone()).collect();
            Ok((
                vec![Event::ClockAdvanced { now: *now, expired: expired.clone() }],
                Outcome::Expired { reservation_ids: expired },
            ))
        }
        #[cfg(feature = "level2")]
        Command::CancelLines { order_id, lines } => cancel_lines(state, order_id, lines),
        #[cfg(feature = "level3")]
        Command::RenameSku { from, to } => rename(state, from, to),
    }
}

fn coupon_percent(state: &State, coupon: Option<&str>) -> Result<u8, Error> {
    match coupon {
        Some(code) => state.coupons.get(code).copied().ok_or(Error::UnknownCoupon),
        None => Ok(0),
    }
}

#[cfg(feature = "level1")]
fn active_reservation<'a>(state: &'a State, reservation_id: &str) -> Result<&'a crate::state::Reservation, Error> {
    let reservation = state.reservations.get(reservation_id).ok_or(Error::UnknownReservation)?;
    if reservation.status != ReservationStatus::Active {
        return Err(Error::ReservationClosed);
    }
    Ok(reservation)
}

fn resolve_lines(state: &State, lines: &[(String, u32)]) -> Vec<(String, u32)> {
    lines.iter().map(|(sku, qty)| (state.resolve(sku).to_string(), *qty)).collect()
}

fn place_order(state: &State, order_id: &str, lines: &[(String, u32)], coupon: Option<&str>) -> Decision {
    if state.orders.contains_key(order_id) {
        return Err(Error::DuplicateOrder);
    }
    if lines.is_empty() {
        return Err(Error::EmptyOrder);
    }
    if lines.iter().any(|(_, qty)| *qty == 0) {
        return Err(Error::InvalidQuantity);
    }
    let lines = resolve_lines(state, lines);
    let mut seen = BTreeSet::new();
    if !lines.iter().all(|(sku, _)| seen.insert(sku.as_str())) {
        return Err(Error::DuplicateSku);
    }
    let percent = coupon_percent(state, coupon)?;
    if let Some((sku, _)) = lines.iter().find(|(sku, qty)| state.stock(sku) < u64::from(*qty)) {
        return Err(Error::OutOfStock(sku.clone()));
    }
    let unit_prices: Vec<Money> = lines.iter().map(|(sku, _)| state.prices.get(sku).copied().unwrap_or(Money::ZERO)).collect();
    let total = money::charge(money::subtotal(&lines, &unit_prices), percent)?;
    Ok((
        vec![Event::OrderPlaced { order_id: order_id.to_string(), lines, unit_prices, percent, total }],
        Outcome::OrderPlaced { total },
    ))
}

#[cfg(feature = "level2")]
fn cancel_lines(state: &State, order_id: &str, lines: &[(String, u32)]) -> Decision {
    let order = state.orders.get(order_id).ok_or(Error::UnknownOrder)?;
    if order.status == OrderStatus::Cancelled {
        return Err(Error::AlreadyCancelled);
    }
    let lines = resolve_lines(state, lines);
    if lines.is_empty() {
        return Err(Error::InvalidCancel);
    }
    let mut seen = BTreeSet::new();
    for (sku, qty) in &lines {
        let remaining = order.lines.iter().find(|(s, _)| s == sku).map_or(0, |(_, q)| *q);
        if *qty == 0 || *qty > remaining || !seen.insert(sku.as_str()) {
            return Err(Error::InvalidCancel);
        }
    }
    let mut rest = order.lines.clone();
    for (sku, qty) in &lines {
        rest.iter_mut().find(|(s, _)| s == sku).unwrap().1 -= qty;
    }
    let total = money::charge(money::subtotal(&rest, &order.unit_prices), order.percent)?;
    let refund = Money::from_sen(order.total.sen() - total.sen());
    Ok((
        vec![Event::LinesCancelled { order_id: order_id.to_string(), lines, refund, total }],
        Outcome::LinesCancelled { refund },
    ))
}

#[cfg(feature = "level3")]
fn rename(state: &State, from: &str, to: &str) -> Decision {
    if state.aliases.contains_key(from) || state.aliases.contains_key(to) || from == to {
        return Err(Error::InvalidRename);
    }
    if !state.known(from) {
        return Err(Error::UnknownSku);
    }
    if state.known(to) {
        if let (Some(a), Some(b)) = (state.prices.get(from), state.prices.get(to)) {
            if a != b {
                return Err(Error::PriceConflict);
            }
        }
        let both = state.orders.values().any(|order| {
            order.status != OrderStatus::Cancelled
                && order.lines.iter().any(|(s, _)| s == from)
                && order.lines.iter().any(|(s, _)| s == to)
        });
        if both {
            return Err(Error::InvalidRename);
        }
    }
    Ok((vec![Event::SkuRenamed { from: from.to_string(), to: to.to_string() }], Outcome::Done))
}
