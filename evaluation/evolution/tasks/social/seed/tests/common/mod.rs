#![allow(dead_code)]

use social::Service;

/// 利用者を登録したサービス。名前の後ろの true は非公開アカウント。
pub fn service(users: &[(&str, bool)]) -> Service {
    let mut service = Service::new();
    for (name, protected) in users {
        service.register(name, *protected).unwrap();
    }
    service
}
