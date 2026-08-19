import os
import sys
import time

from dotenv import load_dotenv
from playwright.sync_api import Error as PlaywrightError
from playwright.sync_api import TimeoutError as PlaywrightTimeoutError
from playwright.sync_api import sync_playwright


ATTENDANCE_ID = "147992"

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


def run(attendance_wait_seconds: int):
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
            f"Waiting up to {attendance_wait_seconds} seconds "
            "for attendance to become available..."
        )

        submit_attendance = page.get_by_role(
            "link",
            name="Submit attendance"
        )

        try:
            submit_attendance.click(
                timeout=attendance_wait_seconds * 1000
            )

            print("Submit attendance clicked.")

        except PlaywrightTimeoutError:
            print(
                "Attendance did not become available within "
                f"{attendance_wait_seconds} seconds."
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
    if len(sys.argv) != 2:
        print("Usage: python login.py <attendance_wait_seconds>")
        sys.exit(1)

    try:
        attendance_wait_seconds = int(sys.argv[1])
    except ValueError:
        print("Attendance wait must be an integer number of seconds.")
        sys.exit(1)

    if attendance_wait_seconds <= 0:
        print("Attendance wait must be greater than zero.")
        sys.exit(1)

    try:
        run(attendance_wait_seconds)

    except PlaywrightTimeoutError as e:
        print(f"Timed out: {e}")
        sys.exit(1)

    except PlaywrightError as e:
        print(f"Playwright error: {e}")
        sys.exit(1)
