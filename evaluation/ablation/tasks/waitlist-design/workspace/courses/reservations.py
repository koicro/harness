"""講座の座席予約。座席の状態はこのモジュールが持つ。"""


class CourseFull(Exception):
    pass


class Course:
    def __init__(self, course_id, capacity):
        self.course_id = course_id
        self.capacity = capacity
        self.attendees = []

    def book(self, user_id):
        if len(self.attendees) >= self.capacity:
            raise CourseFull(self.course_id)
        self.attendees.append(user_id)

    def cancel(self, user_id):
        self.attendees.remove(user_id)
