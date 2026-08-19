import os
import sys
import time

from dotenv import load_dotenv
from playwright.sync_api import Error as PlaywrightError
from playwright.sync_api import TimeoutError as PlaywrightTimeoutError
from playwright.sync_api import sync_playwright


JOIN_WAIT_MINUTES = 20
NAVIGATION_RETRIES = 3
NAVIGATION_RETRY_DELAY = 5


load_dotenv()

username = os.environ["ONLINE_CLASS_USERNAME"]
password = os.environ["ONLINE_CLASS_PASSWORD"]
roll_number = os.environ["ONLINE_CLASS_ROLL_NUMBER"]
section = os.environ["ONLINE_CLASS_SECTION"]
url = os.environ["ONLINE_CLASS_URL"]

relay_url = f"{url}/student/relay"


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


def run(duration_seconds: int):
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=False)

        page = browser.new_page()

        # Login page
        goto_with_retry(page, url)

        print("Page loaded:", page.title())

        page.locator("#email").fill(username)
        page.locator("#password").fill(password)

        print("Username and password filled.")

        page.get_by_role("button", name="Sign In").click()

        print("Sign In clicked.")

        page.wait_for_url("**/student/dashboard")

        print("Login successful.")
        print("Dashboard URL:", page.url)

        # Relay page
        goto_with_retry(page, relay_url)

        print("Relay page loaded.")
        print("Current URL:", page.url)

        # Wait for class to become available
        join_button = page.get_by_role("button", name="Join Now")

        print(
            f"Waiting up to {JOIN_WAIT_MINUTES} minutes "
            "for the class to become available..."
        )

        try:
            join_button.click(
                timeout=JOIN_WAIT_MINUTES * 60 * 1000
            )

            print("Join Now clicked.")

        except PlaywrightTimeoutError:
            print(
                f"No class became available within "
                f"{JOIN_WAIT_MINUTES} minutes."
            )
            return

        # Fill session details
        page.get_by_placeholder(
            "Enter your roll number"
        ).fill(roll_number)

        page.get_by_placeholder(
            "e.g. Section A / Class 10"
        ).fill(section)

        print("Roll number and section filled.")

        # Join session
        page.get_by_role(
            "button",
            name="Join Session"
        ).click()

        print("Join Session clicked.")
        print(
            f"Keeping browser open for "
            f"{duration_seconds} seconds."
        )

        time.sleep(duration_seconds)

        print("Class duration completed. Closing browser.")


if __name__ == "__main__":
    if len(sys.argv) != 2:
        print("Usage: python login.py <duration_seconds>")
        sys.exit(1)

    try:
        duration_seconds = int(sys.argv[1])
    except ValueError:
        print("Duration must be an integer number of seconds.")
        sys.exit(1)

    if duration_seconds <= 0:
        print("Duration must be greater than zero.")
        sys.exit(1)

    run(duration_seconds)
