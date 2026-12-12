def needs_plow(depth_cm: int) -> bool:
    """積雪が10 cmを超えたら除雪を要請する。"""
    return depth_cm >= 10
