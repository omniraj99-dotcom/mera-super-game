from playwright.sync_api import sync_playwright
import time
import base64

def create_dummy_image():
    with open('dummy.jpg', 'wb') as f:
        f.write(base64.b64decode("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="))

def run():
    create_dummy_image()
    with sync_playwright() as p:
        browser = p.chromium.launch()
        context1 = browser.new_context(viewport={'width': 800, 'height': 600})
        context2 = browser.new_context(viewport={'width': 800, 'height': 600})

        page1 = context1.new_page()
        page2 = context2.new_page()

        page2.on("console", lambda msg: print(f"Page2 Console: {msg.text}"))

        page1.goto("http://localhost:8000")
        page2.goto("http://localhost:8000")

        time.sleep(2)
        uun1 = page1.locator("#userUUN").inner_text()
        uun2 = page2.locator("#userUUN").inner_text()

        page1.fill("#targetUUNInput", uun2)
        page1.click("#connectBtn")

        time.sleep(3)
        page1.fill("#messageInput", "Hello")
        time.sleep(0.5)

        page1.set_input_files('input#fileInput', 'dummy.jpg')
        time.sleep(4)

        img_locator = page2.locator(".message-image").first

        if img_locator.count() > 0:
            print("Successfully found image in receiver chat!")
        else:
            print("Image not found in receiver chat.")

        browser.close()

if __name__ == '__main__':
    run()
