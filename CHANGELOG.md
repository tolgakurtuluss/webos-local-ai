# Changelog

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
