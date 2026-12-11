"""金額の表示。"""

from report.config import get_settings


def format_amount(value):
    settings = get_settings()
    return f"{value:.{settings['precision']}f} {settings['currency']}"
