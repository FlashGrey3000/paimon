import os

from dotenv import load_dotenv
from playwright.sync_api import sync_playwright

load_dotenv()

username = os.environ["ONLINE_CLASS_USERNAME"]
password = os.environ["ONLINE_CLASS_PASSWORD"]
url = os.environ["ONLINE_CLASS_URL"]


with sync_playwright() as p:
    browser = p.chromium.launch(headless=False)

    page = browser.new_page()

    print(f"Opening {url}")
    page.goto(url)

    print("Page loaded:", page.title())

    page.locator("#email").fill(username)
    page.locator("#password").fill(password)

    print("Username and password filled.")

    page.get_by_role("button", name="Sign In").click()

    page.wait_for_url("**/student/dashboard")

    print("Login successful.")
    print("Dashboard URL:", page.url)

    page.goto(f"{url}/student/relay")

    print("Relay page loaded.")
    print("Current URL:", page.url)

    input("Press Enter to close...")

    browser.close()