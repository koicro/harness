use std::fmt;

/// 操作の誤り。複数の誤りに当たるときに返すものは POLICY.md の R1 に従う。
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Error {
    /// 氏名が規則（前後の空白を除いて 1〜50 文字）に合わない。
    InvalidName,
    /// 会員がいない、または退会している（M4）。
    UnknownMember,
    /// イベントがない。
    UnknownEvent,
    /// イベントの題名または定員が規則に合わない。
    InvalidEvent,
    /// 定員に達している。
    Full,
    /// 操作は分かるが、許されていない。
    NotAllowed,
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let text = match self {
            Error::InvalidName => "invalid member name",
            Error::UnknownMember => "unknown member",
            Error::UnknownEvent => "unknown event",
            Error::InvalidEvent => "invalid event",
            Error::Full => "event is full",
            Error::NotAllowed => "not allowed",
        };
        f.write_str(text)
    }
}

impl std::error::Error for Error {}
