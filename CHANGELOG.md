# Changelog

## 0.7.0 (in progress)
- Phone chat: the phone page is now a full chat. Replies stream to the phone while the TV generates them (still one model on the TV, no extra RAM), and the page shows the last 40 messages when it opens. Changing the QR code disconnects phones that used the old code.
- Button remote support: the arrow keys move focus between every button and field without a Magic Remote pointer, the chat box scrolls and then hands focus back, and the focus stays in place when a list is redrawn (Models, API, Settings, download bar).
- TV commands: short messages like "volume down", "volume 20", "mute", "open YouTube", "switch to HDMI 2" or "screen off" (in all five languages) are done by the TV instead of the model. A fixed list of Luna calls runs in the relay with `luna-send`, so commands from the phone also work while YEREL is in the background; the TV then shows a short notification. Turning the screen off asks first, and any key on the remote turns it back on. Both can be turned off in Settings → TV commands (chat, and phone separately). App and input names are matched against the TV's own app list and inputs; an unknown name goes to the model as a normal message.
- Back key: goes to the menu, then to the Chat tab, and closes the app only from there (`disableBackHistoryAPI`).
- Tests: `relay/tv_test.go` and `tests/tvcmd-test.js` for TV commands (with a fake `luna-send`), `relay/phone_test.go` for the phone bridge, `tests/nav-test.js` for remote navigation, and the UI smoke test checks that the phone sees the TV chat.

## 0.6.1
- Fix: the app could stay on "Starting service" forever when the Luna service ran restricted (jailed) and could not see the app folder. The service now detects this and the app shows the one-time `elevate-service` command (Homebrew Channel) right away.
- Luna calls time out after 4–8 seconds instead of 25, so a failure is shown quickly.
- README: the permission step is part of the installation and must be repeated after updates.

## 0.6.0
- Model storage: models can live on a USB drive (Models → Model storage). Only the TV's internal storage and mounted USB drives can be picked; if the drive is unplugged the app says so instead of failing silently.
- Resumable downloads: a cut download keeps its `.part` file and continues with an HTTP Range request (the existing part is re-hashed so the SHA-256 check still covers the whole file). Cancelling still removes it.
- Chat history is kept across app restarts (last 40 messages, on the TV only); "New chat" clears it.
- Optional start at TV boot (Settings → Background service) through the Homebrew Channel `init.d` folder; the script follows port changes.
- Tests: Go tests for downloads/resume, storage selection and the boot script; `scripts/ui-smoke.sh` runs the real relay with a fake engine and checks the UI in two languages. Both run in CI before packaging.
- GitHub issue templates for bug reports and "works on my TV" reports.

## 0.5.4
- Security: management endpoints now need a per-start admin token that only the app can read (Luna service or `admin.token` in the app folder). Web pages opened in the TV browser can no longer read API keys or change settings. CORS for management endpoints is limited to the app itself.
- Security: requests to `/v1` and `/e/*` that come from a web page on the TV need an API key; tools without a browser origin (curl on the TV) work as before.
- Security: the phone code is now 16 hex characters and wrong codes are limited to 10 per minute per IP.
- Stability: if the engine exits unexpectedly it is restarted automatically (up to 3 times in 5 minutes); the previous log is kept as `server.crash.log` and Settings shows the crash count.
- UI: percentages are formatted per language (16% / 16 % / %16); "Generation speed" is now "Last reply speed".
- CI: Go unit tests (`relay/security_test.go`) run before packaging.

## 0.5.3
- Release workflow now publishes the `.ipk`, source archives (`.zip` and `.tar.gz`), `SHA256SUMS.txt` and `BUILD_INFO.txt`, and prints the checksums in the job summary.
- Removed the developer line from the READMEs and from Settings → About.

## 0.5.2
- The app is now called **YEREL** in every language, the launcher title and the documentation.
- README: screenshots with captions (`docs/screenshots`). The API key shown in one screenshot is hidden.

## 0.5.1
- App id renamed to `com.tk.localai`.
- New logo: four olive-green panes with black shadows and a white-to-cream pulse line (`app/logo.svg`, launcher icons regenerated).

## 0.5.0
- New look based on the shadcn preset `b6tOz2I0x` (olive theme, Geist font, Hugeicons icons), adapted for a 10-foot UI and old Chromium (no Tailwind/React, plain CSS tokens). Fonts and icons are bundled, no network needed.
- Multi-architecture packaging: `start.sh` picks `llama-server-<arch>` and `relay-<arch>` by `uname -m` (armv7, arm64). CI builds both.
- Phone page uses the same theme and font (served from the relay).
- Docs: `docs/COMPATIBILITY.md`.

## 0.4.0
- Multilingual UI: Türkçe, English, Deutsch, Français, Español (`app/lang.js`).
- API tab: OpenAI-compatible `/v1` for other devices, API keys, custom endpoints (`/e/<name>`).
- Configurable port (asked on first run, changeable in Settings); the engine port is picked automatically.
- "Write from your phone" QR card is only shown on the Chat tab; the phone page is localized.
- Relay error codes are translated in the UI.

## 0.3.0
- Tabs: Chat, Models, Diagnostics, Settings. First-run device check, in-app model download/search/delete.
- Start the background service from the app (small Luna JS service), no SSH needed.

## 0.2.0
- Redesigned UI, phone input through a QR code (Go relay).

## 0.1.0
- Static ARMv7 `llama-server` build and a basic chat UI as a webOS `.ipk`.
