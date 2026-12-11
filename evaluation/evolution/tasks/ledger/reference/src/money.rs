use std::fmt;

use serde::{Deserialize, Deserializer, Serialize, Serializer};

use crate::error::Error;

const PRICE_LIMIT_SEN: i64 = 100_000_000 * 100;

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct Money(i64);

impl Money {
    pub const ZERO: Money = Money(0);

    pub fn from_sen(sen: i64) -> Money {
        Money(sen)
    }

    pub fn sen(self) -> i64 {
        self.0
    }

    pub fn parse_price(text: &str) -> Result<Money, Error> {
        let money = parse_decimal(text).ok_or(Error::InvalidPrice)?;
        if text.starts_with('-') || money.0 >= PRICE_LIMIT_SEN || text.split('.').next().is_some_and(|w| w.len() > 9) {
            return Err(Error::InvalidPrice);
        }
        Ok(money)
    }

    pub fn checked_sub(self, other: Money) -> Option<Money> {
        self.0.checked_sub(other.0).map(Money)
    }
}

/// `[-]digits[.d{1,2}]`
fn parse_decimal(text: &str) -> Option<Money> {
    let (negative, body) = match text.strip_prefix('-') {
        Some(rest) => (true, rest),
        None => (false, text),
    };
    let (whole, fraction) = match body.split_once('.') {
        Some((w, f)) => (w, Some(f)),
        None => (body, None),
    };
    let digits = |part: &str| !part.is_empty() && part.bytes().all(|b| b.is_ascii_digit());
    if !digits(whole) || fraction.is_some_and(|f| !digits(f) || f.len() > 2) || whole.len() > 17 {
        return None;
    }
    let yen: i64 = whole.parse().ok()?;
    let sen: i64 = match fraction {
        Some(f) if f.len() == 1 => f.parse::<i64>().ok()? * 10,
        Some(f) => f.parse().ok()?,
        None => 0,
    };
    let value = yen.checked_mul(100)?.checked_add(sen)?;
    Some(Money(if negative { -value } else { value }))
}

impl fmt::Display for Money {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let sign = if self.0 < 0 { "-" } else { "" };
        let abs = self.0.unsigned_abs();
        write!(f, "{sign}{}.{:02}", abs / 100, abs % 100)
    }
}

impl Serialize for Money {
    fn serialize<S: Serializer>(&self, serializer: S) -> Result<S::Ok, S::Error> {
        if cfg!(feature = "level4") { serializer.serialize_str(&self.to_string()) } else { serializer.serialize_i64(self.0) }
    }
}

impl<'de> Deserialize<'de> for Money {
    /// 版 1 の銭単位の整数と、版 2 の10進文字列の両方を読む。
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Self, D::Error> {
        #[derive(Deserialize)]
        #[serde(untagged)]
        enum Raw {
            Sen(i64),
            Text(String),
        }
        match Raw::deserialize(deserializer)? {
            Raw::Sen(sen) => Ok(Money(sen)),
            Raw::Text(text) => parse_decimal(&text).ok_or_else(|| serde::de::Error::custom(format!("金額ではありません: {text}"))),
        }
    }
}

pub(crate) fn subtotal(lines: &[(String, u32)], unit_prices: &[Money]) -> i128 {
    lines.iter().zip(unit_prices).map(|((_, qty), price)| i128::from(price.0) * i128::from(*qty)).sum()
}

pub(crate) fn charge(subtotal_sen: i128, percent: u8) -> Result<Money, Error> {
    let amount = subtotal_sen * i128::from(100 - percent) * 110 / 10_000;
    i64::try_from(amount).map(Money).map_err(|_| Error::AmountTooLarge)
}

/// 請求額を明細の小計の比で配分する（最大剰余法、同じ端数は前の明細を先）。
pub(crate) fn allocate(total: Money, lines: &[(String, u32)], unit_prices: &[Money]) -> Vec<Money> {
    let subs: Vec<i128> = lines.iter().zip(unit_prices).map(|((_, q), p)| i128::from(p.0) * i128::from(*q)).collect();
    let sum: i128 = subs.iter().sum();
    if sum == 0 {
        return vec![Money::ZERO; lines.len()];
    }
    let t = i128::from(total.0);
    let mut shares: Vec<i128> = subs.iter().map(|s| t * s / sum).collect();
    let remainders: Vec<i128> = subs.iter().map(|s| t * s % sum).collect();
    let mut left = t - shares.iter().sum::<i128>();
    let mut order: Vec<usize> = (0..lines.len()).collect();
    order.sort_by(|a, b| remainders[*b].cmp(&remainders[*a]).then(a.cmp(b)));
    for index in order {
        if left == 0 {
            break;
        }
        shares[index] += 1;
        left -= 1;
    }
    shares.into_iter().map(|s| Money(s as i64)).collect()
}
