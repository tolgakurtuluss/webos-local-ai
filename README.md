# YEREL

**A local AI assistant for LG webOS TVs**

Run a small language model **on your LG webOS TV** and chat with it from the TV, from your phone (QR code),
or from other apps on your network (OpenAI-compatible API). Everything runs locally, no cloud.

Developed by TK. [Türkçe README](README.tr.md)

<img src="app/logo.svg" width="96" alt="logo">

## Screenshots
Screenshots from a real TV (ARMv7, ~1.1 GB RAM) running SmolLM2 135M.

### Chat: start screen
Suggestions for a quick start and the QR card for typing from your phone.

<img src="docs/screenshots/01-chat.png" width="720" alt="Chat start screen">

### Chat: streaming reply
A reply generated on the TV itself.

<img src="docs/screenshots/02-chat-reply.png" width="720" alt="Chat reply">

### Models: device check and recommendations
The device check and the models that fit this TV, with download buttons.

<img src="docs/screenshots/03-models.png" width="720" alt="Models tab">

### Diagnostics: live CPU, memory and model process
Per-core CPU, memory/swap, model process usage, temperature and generation speed (4.1 tokens/s here).

<img src="docs/screenshots/04-diagnostics.png" width="720" alt="Diagnostics tab">

### Diagnostics: another sample
The same tab at 1.9 tokens/s.

<img src="docs/screenshots/05-diagnostics-idle.png" width="720" alt="Diagnostics tab, second sample">

### API: OpenAI-compatible endpoint and keys
Enable network access, create keys and copy a ready-to-use request (the key is hidden in this image).

<img src="docs/screenshots/06-api.png" width="720" alt="API tab">

### Settings: language, service, port and parameters
Language (5 languages), background service with a configurable port, AI engine controls and parameters.

<img src="docs/screenshots/07-settings.png" width="720" alt="Settings tab">

### Settings: system prompt and engine log
The system prompt and the engine log, with prompt and generation speeds per request.

<img src="docs/screenshots/08-engine-log.png" width="720" alt="Settings, system prompt and engine log">

### Using the TV from another device
An Android chat client pointed at the TV's OpenAI-compatible endpoint, and a conversation with the model running on the TV.

<img src="docs/screenshots/09-client-server-setup.jpg" width="300" alt="Client app server setup"> <img src="docs/screenshots/10-client-chat.jpg" width="300" alt="Client app chat">

## Features
- **On-device LLM**: `llama.cpp` cross-compiled for ARMv7 (NEON), packaged as a webOS `.ipk`.
- **Chat UI** designed for the TV remote, streaming replies and tokens/s readout.
- **Write from your phone**: scan the QR on the Chat tab and type (or dictate) from your phone.
- **Models tab**: device check (CPU, RAM, storage), recommended models that fit the device, download with
  progress and sha256 check, delete, and search Hugging Face for any GGUF model. No SSH needed.
- **Diagnostics tab**: live CPU (per core), memory/swap, model process usage, temperature while generating.
- **API tab**: OpenAI-compatible `/v1` for other devices, API keys, and custom endpoints (`POST /e/<name>`).
  See [docs/API.md](docs/API.md).
- **Look**: design tokens from the shadcn preset `b6tOz2I0x` (olive, Geist, Hugeicons), bundled offline.
- **Settings**: language (Türkçe, English, Deutsch, Français, Español), port, context length, threads,
  max reply length, system prompt, engine log.
- **No SSH after install**: a small Luna JS service starts and stops the background server from the app.

## Requirements
- An LG webOS TV with **root access** and the ability to install a dev `.ipk` (e.g. Developer Mode).
- ARMv7 with NEON (most LG webOS TVs); an arm64 build is also produced by CI but is untested. See [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md). The smallest recommended model needs roughly 250 MB of free RAM.
- Tested by the author on a webOS TV with ~1.1 GB RAM using SmolLM2-135M; version 0.4.0 features are new
  and less tested. Please open issues with your TV model and the logs shown in Settings.

## Install
1. Download the `.ipk` from the [Releases](../../releases) page (built by GitHub Actions), or build it yourself.
2. Copy it to the TV and install:
   ```sh
   scp com.tk.localai_*_all.ipk root@TV_IP:/tmp/
   luna-send -i -f luna://com.webos.appInstallService/dev/install \
     '{"id":"com.tk.localai","ipkUrl":"/tmp/com.tk.localai_0.5.2_all.ipk","subscribe":true}'
   ```
   (`ares-install` from the webOS CLI works too.)
3. Open **YEREL**. On first run choose a port (default 8884), then pick a model on the Models tab.

If the app cannot start its service, it shows the command to run once over SSH:
`sh /media/developer/apps/usr/palm/applications/com.tk.localai/start.sh start 8884`.

## Build
Requires Ubuntu (or CI) with `gcc-arm-linux-gnueabi`, `g++-arm-linux-gnueabi`, `cmake`, Go 1.22+, Node 20+.
```sh
npm install -g @webos-tools/cli
ARCH=armv7 scripts/build-llama.sh   # static llama-server (pinned llama.cpp commit); ARCH=arm64 for 64-bit
scripts/build-relay.sh   # Go relay + API server
scripts/package.sh       # dist/com.tk.localai_<version>_all.ipk
```
The `.github/workflows/build.yml` workflow does the same on every push and attaches the `.ipk` to tagged releases.

## Upgrading from 0.5.0 or older
The app id changed from the old id to `com.tk.localai` in 0.5.1, so it installs as a separate app and keeps your
models and settings (`/home/root/llm`). On first start it asks for a port again and replaces the old background
service. You can then remove the old app:
`luna-send -i -f luna://com.webos.appInstallService/dev/remove '{"id":"<old-app-id>","subscribe":true}'`.

## Layout
| Path | What |
|---|---|
| `app/` | webOS web app (TV UI `index.html`, translations `lang.js`, phone page `ui/m.html`, `start.sh`) |
| `service/` | Luna JS service that starts/stops the relay from the app |
| `relay/` | Go server: model manager, llama-server supervisor, diagnostics, phone bridge, API keys/endpoints |
| `scripts/` | build and packaging scripts |
| `docs/` | API and compatibility docs, `screenshots/` used by this README |

## Add a language
Copy a block in `app/lang.js`, translate the values and set `_n` to the language name. CI checks that every
language has all the keys of `en`. The phone page strings are in `app/ui/m.html`.

## Security notes
- The relay listens on all interfaces (needed for the phone page and API). Management endpoints and the
  chat engine are reachable only from the TV itself; network clients can use `/v1` and `/e/*` only when the
  API is enabled and they send a valid key.
- API keys are stored in plain text in `/home/root/llm/api.json` (mode 0600). Traffic is plain HTTP, so use
  it on a trusted network only.

## Roadmap
Remote microphone input and triggering LG (Luna) services from the assistant.

## License
MIT, see [LICENSE](LICENSE) and [THIRD_PARTY.md](THIRD_PARTY.md). Models have their own licenses.
