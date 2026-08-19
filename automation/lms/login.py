import os
import sys
import time

from dotenv import load_dotenv
from playwright.sync_api import Error as PlaywrightError
from playwright.sync_api import TimeoutError as PlaywrightTimeoutError
from playwright.sync_api import sync_playwright


ATTENDANCE_ID = "147992"

ATTENDANCE_WAIT_MINUTES = 15
NAVIGATION_RETRIES = 3
NAVIGATION_RETRY_DELAY = 5


load_dotenv()

username = os.environ["LMS_USERNAME"]
password = os.environ["LMS_PASSWORD"]
url = os.environ["LMS_URL"]

attendance_url = f"{url}/mod/attendance/view.php?id={ATTENDANCE_ID}"


def goto_with_retry(page, target_url: str):
    for attempt in range(1, NAVIGATION_RETRIES + 1):
        try:
            print(
                f"Opening {target_url} "
                f"(attempt {attempt}/{NAVIGATION_RETRIES})"
            )

            page.goto(target_url)

            return

        except PlaywrightError as e:
            print(f"Navigation failed: {e}")

            if attempt == NAVIGATION_RETRIES:
                raise

            print(
                f"Retrying in {NAVIGATION_RETRY_DELAY} seconds..."
            )

            time.sleep(NAVIGATION_RETRY_DELAY)


def run():
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=False)
        page = browser.new_page()

        # Login
        goto_with_retry(page, url)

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

        # Attendance page
        goto_with_retry(page, attendance_url)

        print("Attendance page loaded.")
        print("Current URL:", page.url)
        print("Page title:", page.title())

        # Wait for attendance to become available
        print(
            f"Waiting up to {ATTENDANCE_WAIT_MINUTES} minutes "
            "for attendance to become available..."
        )

        submit_attendance = page.get_by_role(
            "link",
            name="Submit attendance"
        )

        try:
            submit_attendance.click(
                timeout=ATTENDANCE_WAIT_MINUTES * 60 * 1000
            )

            print("Submit attendance clicked.")

        except PlaywrightTimeoutError:
            print(
                "Attendance did not become available within "
                f"{ATTENDANCE_WAIT_MINUTES} minutes."
            )
            return

        # Select "Present"
        present = page.locator(
            "label.form-check-label",
            has_text="Present"
        )

        present.click()

        print("Present selected.")

        # Submit attendance
        save_changes = page.locator("#id_submitbutton")

        save_changes.click()

        page.wait_for_load_state("domcontentloaded")

        print("Attendance submitted successfully.")
        print("Current URL:", page.url)
        print("Page title:", page.title())

        input("Press Enter to close the browser...")

        browser.close()


if __name__ == "__main__":
    try:
        run()

    except PlaywrightTimeoutError as e:
        print(f"Timed out: {e}")
        sys.exit(1)

    except PlaywrightError as e:
        print(f"Playwright error: {e}")
        sys.exit(1)