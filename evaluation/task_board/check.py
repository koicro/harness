"""Run with Python Playwright and local Chrome."""
import argparse
from pathlib import Path
from shutil import copytree
from tempfile import TemporaryDirectory

from playwright.sync_api import expect, sync_playwright


def check(browser, folder, changed=False, upgrade_from=None):
    with TemporaryDirectory() as directory:
        root = Path(directory)
        copytree(upgrade_from or folder, root, dirs_exist_ok=True)
        page = browser.new_page()
        page.set_default_timeout(5000)
        page.goto((root / "index.html").as_uri())
        get = page.get_by_test_id
        cards = page.locator('[data-testid="card"]:visible')

        def card(title):
            return cards.filter(has_text=title)

        def names(*titles):
            expect(cards).to_have_count(len(titles))
            for title in titles:
                expect(card(title)).to_have_count(1)

        def save(title, memo):
            get("title").fill(title)
            get("memo").fill(memo)
            get("save").click()

        for title, memo in (("Alpha", "one"), ("Beta", "needle")):
            get("new").click()
            save(title, memo)
        names("Alpha", "Beta")
        card("Alpha").get_by_test_id("edit").click()
        save("Gamma", "second")
        for query, title in (("eedl", "Beta"), ("amm", "Gamma")):
            get("search").fill(query)
            names(title)
        get("search").fill("")
        last_title = "Gamma" if "Gamma" in cards.last.inner_text() else "Beta"
        card(last_title).get_by_test_id("pin").click()
        expect(cards.first).to_contain_text(last_title)
        card("Beta").get_by_test_id("done").click()
        if changed and not upgrade_from:
            names("Gamma")
            get("completed-view").click()
        expect(card("Beta").get_by_test_id("done")).to_have_attribute("aria-pressed", "true")
        card("Beta").get_by_test_id("archive").click()
        if upgrade_from:
            copytree(folder, root, dirs_exist_ok=True)
        page.reload()
        get("archive-view").click()
        names("Beta")
        get("search").fill("absent")
        names()
        get("search").fill("")
        archived_actions = all(card("Beta").get_by_test_id(action).is_visible()
                               for action in ("edit", "done", "pin", "archive"))
        card("Beta").get_by_test_id("archive").click()
        get("active").click()
        if changed:
            names("Gamma")
            get("completed-view").click()
            names("Beta")
            get("search").fill("absent")
            names()
            get("search").fill("")
            card("Beta").get_by_test_id("done").click()
            names()
            get("active").click()
        names("Beta", "Gamma")
        expect(card(last_title).get_by_test_id("pin")).to_have_attribute("aria-pressed", "true")
        get("new").click()
        get("title").fill("   ")
        if get("save").is_enabled():
            get("save").click()
        page.reload()
        get("active").click()
        names("Beta", "Gamma")
        print("PASS workflow")
        if not archived_actions:
            raise AssertionError("Archived card lacks one or more required actions")
        print("PASS archive actions available")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("workspace", type=Path)
    parser.add_argument("--changed", action="store_true")
    parser.add_argument("--upgrade-from", type=Path)
    args = parser.parse_args()
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(channel="chrome", headless=True)
        check(browser, args.workspace, args.changed or bool(args.upgrade_from), args.upgrade_from)
