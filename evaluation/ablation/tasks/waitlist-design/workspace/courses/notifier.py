"""利用者への通知。メールを送るだけで、予約の状態は知らない。"""


def send(user_id, subject, body):
    print(f"to={user_id} subject={subject}")
