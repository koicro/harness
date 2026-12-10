"""海外向けの書き出し。"""

from report.config import get_settings
from report.summary import format_amount


def export_usd(values):
    settings = get_settings()
    settings["currency"] = "USD"
    settings["precision"] = 2
    return [format_amount(value) for value in values]
