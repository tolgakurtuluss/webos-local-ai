# Changelog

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
