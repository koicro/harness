//! 金額。銭単位の整数で持ち、浮動小数点は使わない。

use std::fmt;

use serde::{Deserialize, Serialize};

use crate::error::Error;

/// 1億円（銭単位）。単価はこれ未満。
const PRICE_LIMIT_SEN: i64 = 100_000_000 * 100;

/// 金額（銭単位）。
#[derive(
    Debug, Clone, Copy, Default, PartialEq, Eq, PartialOrd, Ord, Hash, Serialize, Deserialize,
)]
#[serde(transparent)]
pub struct Money(i64);

impl Money {
    pub const ZERO: Money = Money(0);

    pub fn from_sen(sen: i64) -> Money {
        Money(sen)
    }

    pub fn sen(self) -> i64 {
        self.0
    }

    /// 単価を `"1200"`、`"0.5"`、`"99999999.99"` の形で受け取る。
    /// 小数部は2桁まで。0 以上 1億円未満。符号、指数、区切り文字は受け付けない。
    pub fn parse_price(text: &str) -> Result<Money, Error> {
        let (whole, fraction) = match text.split_once('.') {
            Some((whole, fraction)) => (whole, Some(fraction)),
            None => (text, None),
        };
        let digits = |part: &str| !part.is_empty() && part.bytes().all(|b| b.is_ascii_digit());
        if !digits(whole) || fraction.is_some_and(|f| !digits(f) || f.len() > 2) || whole.len() > 9
        {
            return Err(Error::InvalidPrice);
        }
        let yen: i64 = whole.parse().map_err(|_| Error::InvalidPrice)?;
        let sen: i64 = match fraction {
            Some(f) if f.len() == 1 => f.parse::<i64>().map_err(|_| Error::InvalidPrice)? * 10,
            Some(f) => f.parse().map_err(|_| Error::InvalidPrice)?,
            None => 0,
        };
        let total = yen * 100 + sen;
        if total >= PRICE_LIMIT_SEN {
            return Err(Error::InvalidPrice);
        }
        Ok(Money(total))
    }

    pub fn checked_sub(self, other: Money) -> Option<Money> {
        self.0.checked_sub(other.0).map(Money)
    }
}

impl fmt::Display for Money {
    /// `1234.50` の形（小数部は常に2桁）。
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let sign = if self.0 < 0 { "-" } else { "" };
        let abs = self.0.unsigned_abs();
        write!(f, "{sign}{}.{:02}", abs / 100, abs % 100)
    }
}

/// 明細の小計（銭）。単価 × 数量の合計を i128 で求める。
pub(crate) fn subtotal(lines: &[(String, u32)], unit_prices: &[Money]) -> i128 {
    lines
        .iter()
        .zip(unit_prices)
        .map(|((_, qty), price)| i128::from(price.0) * i128::from(*qty))
        .sum()
}

/// 請求額: 小計 × (100 − 割引率) / 100 × 110 / 100 の銭未満を切り捨てる。
pub(crate) fn charge(subtotal_sen: i128, percent: u8) -> Result<Money, Error> {
    let amount = subtotal_sen * i128::from(100 - percent) * 110 / 10_000;
    i64::try_from(amount)
        .map(Money)
        .map_err(|_| Error::AmountTooLarge)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses_prices() {
        assert_eq!(Money::parse_price("1200"), Ok(Money(120_000)));
        assert_eq!(Money::parse_price("0.5"), Ok(Money(50)));
        assert_eq!(Money::parse_price("0.18"), Ok(Money(18)));
        assert_eq!(Money::parse_price("99999999.99"), Ok(Money(9_999_999_999)));
        for bad in [
            "",
            "-1",
            "+1",
            "1e3",
            "1.234",
            "100000000",
            "1,000",
            ".5",
            "1.",
            "abc",
        ] {
            assert_eq!(Money::parse_price(bad), Err(Error::InvalidPrice), "{bad}");
        }
    }

    #[test]
    fn displays_two_decimals() {
        assert_eq!(Money(123_450).to_string(), "1234.50");
        assert_eq!(Money(5).to_string(), "0.05");
        assert_eq!(Money(-5).to_string(), "-0.05");
    }

    #[test]
    fn charge_truncates_once() {
        // 0.18 + 0.69 + 1.13 = 2.00 円。浮動小数点だと 1.9999… になる。
        let lines = vec![
            ("a".to_string(), 1),
            ("b".to_string(), 1),
            ("c".to_string(), 1),
        ];
        let prices = [Money(18), Money(69), Money(113)];
        assert_eq!(charge(subtotal(&lines, &prices), 0), Ok(Money(220)));
        assert_eq!(charge(30_100, 10), Ok(Money(29_799)));
    }
}
