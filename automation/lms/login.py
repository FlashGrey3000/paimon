import os

from dotenv import load_dotenv
from playwright.sync_api import sync_playwright

load_dotenv()

username = os.environ["LMS_USERNAME"]
password = os.environ["LMS_PASSWORD"]
url = os.environ["LMS_URL"]

attendance_url = f"{url}/mod/attendance/view.php?id=147992"


with sync_playwright() as p:
    browser = p.chromium.launch(headless=False)

    page = browser.new_page()

    print(f"Opening {url}")
    page.goto(url)

    print("Page loaded:", page.title())

    page.locator("#username").fill(username)
    page.locator("#password").fill(password)

    print("Username and password filled.")

    page.locator("#loginbtn").click()

    print("Log in clicked.")

    page.wait_for_load_state("domcontentloaded")

    print("Login successful.")
    print("Current URL:", page.url)
    print("Page title:", page.title())

    page.goto(attendance_url)
    page.wait_for_load_state("domcontentloaded")

    print("Attendance page loaded.")
    print("Current URL:", page.url)
    print("Page title:", page.title())

    input("Press Enter to close the browser...")

    browser.close()