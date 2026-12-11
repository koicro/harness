use std::fmt;

/// 操作の誤り。複数の誤りに当たるときに返すものは POLICY.md の E1 に従う。
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Error {
    /// 利用者名が規則（英小文字・数字・`_` の 1〜15 文字）に合わない。
    InvalidName,
    /// 同じ名前の利用者がすでにいる。
    DuplicateUser,
    /// 利用者がいない。
    UnknownUser,
    /// 投稿がない、または操作する人から見えない（P1）。
    UnknownPost,
    /// 投稿の本文が規則に合わない。
    InvalidPost,
    /// 操作は分かるが、許されていない。
    NotAllowed,
    /// 承認・拒否するフォロー申請がない。
    NoRequest,
    /// ブロックしている・されている相手との操作（依頼 1）。
    Blocked,
    /// 操作する人が凍結中（依頼 4）。
    Suspended,
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let text = match self {
            Error::InvalidName => "invalid user name",
            Error::DuplicateUser => "user already exists",
            Error::UnknownUser => "unknown user",
            Error::UnknownPost => "unknown post",
            Error::InvalidPost => "invalid post text",
            Error::NotAllowed => "not allowed",
            Error::NoRequest => "no such follow request",
            Error::Blocked => "blocked",
            Error::Suspended => "suspended",
        };
        f.write_str(text)
    }
}

impl std::error::Error for Error {}
