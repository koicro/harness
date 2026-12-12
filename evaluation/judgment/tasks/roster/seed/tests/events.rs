use events::{Error, Service};

#[test]
fn create_event_validates_title_and_capacity() {
    let mut s = Service::new();
    let a = s.join("山田 太郎").unwrap();
    assert_eq!(s.create_event(a, "  ", 10), Err(Error::InvalidEvent));
    assert_eq!(s.create_event(a, "勉強会", 0), Err(Error::InvalidEvent));
    let e = s.create_event(a, " 勉強会 ", 10).unwrap();
    let view = s.event(e).unwrap();
    assert_eq!(
        (
            view.title.as_str(),
            view.organizer,
            view.capacity,
            view.applicants
        ),
        ("勉強会", a, 10, 0)
    );
}

// E2: 先着順で、定員に達していれば Full。重ねて申し込んでも1件。
#[test]
fn applications_are_first_come_first_served() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    let a = s.join("山田 太郎").unwrap();
    let b = s.join("鈴木 一郎").unwrap();
    let e = s.create_event(organizer, "勉強会", 1).unwrap();
    s.apply(a, e).unwrap();
    s.apply(a, e).unwrap();
    assert_eq!(s.apply(b, e), Err(Error::Full));
    assert_eq!(s.event(e).unwrap().applicants, 1);
    s.cancel(a, e).unwrap();
    s.apply(b, e).unwrap();
    assert_eq!(s.applied_events(b).unwrap(), vec![e]);
    assert!(s.applied_events(a).unwrap().is_empty());
}

// E3: 退会した会員の申込みは残り、定員の計算にも含める。
#[test]
fn applications_of_retired_members_remain() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    let a = s.join("山田 太郎").unwrap();
    let b = s.join("鈴木 一郎").unwrap();
    let e = s.create_event(organizer, "勉強会", 1).unwrap();
    s.apply(a, e).unwrap();
    s.retire(a).unwrap();
    assert_eq!(s.event(e).unwrap().applicants, 1);
    assert_eq!(s.apply(b, e), Err(Error::Full));
}

// E4: 主催しているイベントがある会員は退会できない。
#[test]
fn organizers_cannot_retire() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    s.create_event(organizer, "勉強会", 10).unwrap();
    assert_eq!(s.retire(organizer), Err(Error::NotAllowed));
}

// R1: 操作する会員の誤りが、対象のイベントの誤りより先。
#[test]
fn member_errors_come_before_event_errors() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    let a = s.join("山田 太郎").unwrap();
    let e = s.create_event(organizer, "勉強会", 10).unwrap();
    s.retire(a).unwrap();
    let mut other = Service::new();
    let o = other.join("他の 主催").unwrap();
    other.create_event(o, "一", 1).unwrap();
    let unknown = other.create_event(o, "二", 1).unwrap();
    assert_eq!(s.apply(a, unknown), Err(Error::UnknownMember));
    assert_eq!(s.apply(organizer, unknown), Err(Error::UnknownEvent));
    assert_eq!(s.apply(a, e), Err(Error::UnknownMember));
}
