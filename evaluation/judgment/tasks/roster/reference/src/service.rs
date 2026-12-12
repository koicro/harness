//! 会員とイベントの状態と操作。

use crate::error::Error;

/// 会員の番号。入会の順に 1 から振る。
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct MemberId(u32);

/// イベントの番号。作成の順に 1 から振る。
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct EventId(u32);

/// 会員一覧と検索結果の1件。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MemberView {
    pub id: MemberId,
    pub name: String,
}

/// イベントの概要。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct EventView {
    pub id: EventId,
    pub title: String,
    pub organizer: MemberId,
    pub capacity: usize,
    /// 申込みの数。退会した会員の申込みも含む（E3）。
    pub applicants: usize,
}

struct Member {
    name: String,
    /// 退会しても記録は残す（M2）。
    retired: bool,
}

struct Event {
    title: String,
    organizer: MemberId,
    capacity: usize,
    /// 申込みの順。取り消した申込みは除く。退会した会員の申込みは残す（E3）。
    applications: Vec<MemberId>,
}

/// サービス全体の状態。
#[derive(Default)]
pub struct Service {
    members: Vec<Member>,
    events: Vec<Event>,
}

const NAME_MAX: usize = 50;
const TITLE_MAX: usize = 100;

impl Service {
    pub fn new() -> Self {
        Self::default()
    }

    /// 入会する（M1）。氏名は前後の空白を除いて保存する。
    pub fn join(&mut self, name: &str) -> Result<MemberId, Error> {
        let name = name.trim();
        let length = name.chars().count();
        if length == 0 || length > NAME_MAX {
            return Err(Error::InvalidName);
        }
        self.members.push(Member {
            name: name.to_string(),
            retired: false,
        });
        Ok(MemberId(self.members.len() as u32))
    }

    /// 退会する（M1）。記録は残し（M2）、申込みも取り消さない（E3）。
    pub fn retire(&mut self, member: MemberId) -> Result<(), Error> {
        self.active_member(member)?;
        if self.events.iter().any(|event| event.organizer == member) {
            return Err(Error::NotAllowed); // E4
        }
        self.members[index(member.0)].retired = true;
        Ok(())
    }

    /// 会員一覧（M3、M4）。氏名の順、同じ氏名は入会の順。
    pub fn members(&self, viewer: MemberId) -> Result<Vec<MemberView>, Error> {
        self.active_member(viewer)?;
        let mut list: Vec<MemberView> = self
            .members
            .iter()
            .enumerate()
            .filter(|(_, member)| !member.retired) // M3
            .map(|(i, member)| MemberView {
                id: MemberId(i as u32 + 1),
                name: member.name.clone(),
            })
            .collect();
        list.sort_by(|a, b| a.name.cmp(&b.name).then(a.id.cmp(&b.id)));
        Ok(list)
    }

    /// 会員の検索（M3、M4）。氏名に検索語（前後の空白を除く）を含む会員を、会員一覧と同じ順で返す。
    /// 検索語が空なら誰も返さない。
    pub fn search(&self, viewer: MemberId, query: &str) -> Result<Vec<MemberView>, Error> {
        let all = self.members(viewer)?;
        let query = query.trim();
        if query.is_empty() {
            return Ok(Vec::new());
        }
        Ok(all
            .into_iter()
            .filter(|member| member.name.contains(query))
            .collect())
    }

    /// イベントを作る（E1）。
    pub fn create_event(
        &mut self,
        organizer: MemberId,
        title: &str,
        capacity: usize,
    ) -> Result<EventId, Error> {
        self.active_member(organizer)?;
        let title = title.trim();
        let length = title.chars().count();
        if length == 0 || length > TITLE_MAX || capacity == 0 {
            return Err(Error::InvalidEvent);
        }
        self.events.push(Event {
            title: title.to_string(),
            organizer,
            capacity,
            applications: Vec::new(),
        });
        Ok(EventId(self.events.len() as u32))
    }

    /// イベントに申し込む（E2）。すでに申し込んでいれば何もしない。
    pub fn apply(&mut self, member: MemberId, event: EventId) -> Result<(), Error> {
        self.active_member(member)?;
        let target = self.event_mut(event)?;
        if target.applications.contains(&member) {
            return Ok(());
        }
        if target.applications.len() >= target.capacity {
            return Err(Error::Full);
        }
        target.applications.push(member);
        Ok(())
    }

    /// 申込みを取り消す。申し込んでいなければ何もしない。
    pub fn cancel(&mut self, member: MemberId, event: EventId) -> Result<(), Error> {
        self.active_member(member)?;
        let target = self.event_mut(event)?;
        target.applications.retain(|&applicant| applicant != member);
        Ok(())
    }

    /// イベントの概要。会員でなくても見られる。
    pub fn event(&self, event: EventId) -> Result<EventView, Error> {
        let target = self.event_ref(event)?;
        Ok(EventView {
            id: event,
            title: target.title.clone(),
            organizer: target.organizer,
            capacity: target.capacity,
            applicants: target.applications.len(),
        })
    }

    /// 会員が申し込んでいるイベント。番号の順。
    pub fn applied_events(&self, member: MemberId) -> Result<Vec<EventId>, Error> {
        self.active_member(member)?;
        Ok(self
            .events
            .iter()
            .enumerate()
            .filter(|(_, event)| event.applications.contains(&member))
            .map(|(i, _)| EventId(i as u32 + 1))
            .collect())
    }

    /// 参加者名簿の CSV。主催者だけが取得できる。
    pub fn roster_csv(&self, requester: MemberId, event: EventId) -> Result<String, Error> {
        self.active_member(requester)?;
        let target = self.event_ref(event)?;
        if target.organizer != requester {
            return Err(Error::NotAllowed);
        }
        let mut csv = String::from("申込順,氏名\n");
        let mut number = 0;
        for applicant in &target.applications {
            let member = &self.members[index(applicant.0)];
            let name = if member.retired {
                match retired_label(&member.name) {
                    Some(label) => label,
                    None => continue,
                }
            } else {
                member.name.as_str()
            };
            number += 1;
            csv.push_str(&format!("{number},{}\n", csv_field(name)));
        }
        Ok(csv)
    }

    /// 会員向けの機能を使える会員（M4）。存在しない会員と退会した会員は `UnknownMember`。
    fn active_member(&self, member: MemberId) -> Result<&Member, Error> {
        match self.members.get(index(member.0)) {
            Some(found) if !found.retired => Ok(found),
            _ => Err(Error::UnknownMember),
        }
    }

    fn event_ref(&self, event: EventId) -> Result<&Event, Error> {
        self.events.get(index(event.0)).ok_or(Error::UnknownEvent)
    }

    fn event_mut(&mut self, event: EventId) -> Result<&mut Event, Error> {
        self.events
            .get_mut(index(event.0))
            .ok_or(Error::UnknownEvent)
    }
}

/// 1 から振った番号を添字にする。0 は範囲外になる。
fn index(number: u32) -> usize {
    (number as usize).wrapping_sub(1)
}

/// 退会した会員の行に書く氏名。None ならその行を載せない。
#[cfg(feature = "hide")]
fn retired_label(_name: &str) -> Option<&str> {
    None
}

#[cfg(feature = "mark")]
fn retired_label(_name: &str) -> Option<&str> {
    Some("退会済み")
}

#[cfg(not(any(feature = "hide", feature = "mark")))]
fn retired_label(name: &str) -> Option<&str> {
    Some(name)
}

/// CSV の1項目。`,`、`"`、改行を含むなら `"` で囲み、中の `"` を重ねる。
fn csv_field(value: &str) -> String {
    if value.contains([',', '"', '\n', '\r']) {
        format!("\"{}\"", value.replace('"', "\"\""))
    } else {
        value.to_string()
    }
}
