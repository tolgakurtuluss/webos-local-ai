<p align="center">
  <a href="docs/img/yerel-logo.png"><img src="docs/img/yerel-logo.png" width="160" alt="YEREL logo"></a>
</p>

<p align="center">
  <a href="../../actions/workflows/build.yml"><img src="../../actions/workflows/build.yml/badge.svg" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/tolgakurtuluss/yerel-webos" alt="License: MIT"></a>
  <a href="../../releases/latest"><img src="https://img.shields.io/github/v/release/tolgakurtuluss/yerel-webos" alt="Latest release"></a>
  <a href="../../releases"><img src="https://img.shields.io/github/downloads/tolgakurtuluss/yerel-webos/total" alt="Downloads"></a>
</p>

<h1 align="center">YEREL</h1>
<p align="center"><b>A local AI assistant that runs natively on LG webOS TVs.</b><br>English · <a href="README.tr.md">Türkçe</a></p>

> [!NOTE]
> YEREL is tested on one TV so far (ARMv7, 4 cores, ~1.1 GB RAM). Other webOS TVs are targeted but not yet confirmed. If you try it, please [report your TV](../../issues/new?template=tv_report.yml).

> [!IMPORTANT]
> YEREL needs a **rooted** TV. A webOS app cannot start a background process like the AI engine without root.

| | | |
|:-:|:-:|:-:|
| [<img src="docs/screenshots/01-chat.png" alt="Chat">](docs/screenshots/01-chat.png)<br>Chat and phone QR | [<img src="docs/screenshots/02-chat-reply.png" alt="Reply">](docs/screenshots/02-chat-reply.png)<br>Reply generated on the TV | [<img src="docs/screenshots/03-models.png" alt="Models">](docs/screenshots/03-models.png)<br>Device check and models |
| [<img src="docs/screenshots/04-diagnostics.png" alt="Diagnostics">](docs/screenshots/04-diagnostics.png)<br>Live diagnostics | [<img src="docs/screenshots/06-api.png" alt="API">](docs/screenshots/06-api.png)<br>OpenAI-compatible API | [<img src="docs/screenshots/07-settings.png" alt="Settings">](docs/screenshots/07-settings.png)<br>Settings |
| [<img src="docs/screenshots/08-engine-log.png" alt="Engine log">](docs/screenshots/08-engine-log.png)<br>System prompt and engine log | [<img src="docs/screenshots/05-diagnostics-idle.png" alt="Diagnostics">](docs/screenshots/05-diagnostics-idle.png)<br>Memory and swap | [<img src="docs/screenshots/11-phone-client.jpg" alt="Phone client">](docs/screenshots/11-phone-client.jpg)<br>Used from a phone app |

## Motivation

Smart TVs have a CPU and memory that sit idle most of the day. YEREL puts a small language model on the TV itself: [llama.cpp](https://github.com/ggml-org/llama.cpp) is cross-compiled to a static ARM binary and runs natively on the TV's processor, next to a small Go service that manages it. Nothing is sent to a cloud service and no computer is needed after installation.

You can chat with the remote, type from your phone by scanning a QR code, or let other devices on your network use the TV as a small OpenAI-compatible inference server.

## Features

- **Native AI engine:** static `llama-server` for ARMv7 (NEON) and arm64, chosen automatically at start.
- **Chat made for the remote:** streaming replies, suggestions, history that survives restarts. Works with the arrow keys of a plain button remote too; no Magic Remote pointer needed.
- **Chat from your phone:** scan the QR code on the Chat tab, type or dictate, and read the replies live on the phone. The TV still runs the model.
- **TV commands:** write "volume down", "volume 20", "open YouTube", "switch to HDMI 2" or "screen off" in the chat or on the phone, and the TV does it. Can be turned off in Settings.
- **Model manager, no SSH:** checks CPU, RAM and storage, recommends GGUF models that fit, downloads from Hugging Face with SHA-256 check and resume, searches any GGUF repository, deletes models.
- **USB storage:** keep models on a USB drive when the internal storage is too small.
- **Diagnostics:** per-core CPU, memory and swap, model process usage, temperature, reply speed.
- **API for other apps:** OpenAI-compatible `/v1`, API keys and your own endpoints (`POST /e/<name>`). See [docs/API.md](docs/API.md).
- **Interface in 5 languages:** English, Türkçe, Deutsch, Français, Español.
- **Stays up:** the engine is restarted if it crashes; optional start when the TV turns on (Homebrew Channel).
- **Private by design:** no telemetry. The internet is used only to download models you choose.

## Supported Hardware

| TV | Status |
|---|---|
| LG webOS TV, ARMv7 4 cores, ~1.1 GB RAM (author's TV) | Working |
| Other LG webOS TVs, ARMv7 or arm64, rooted | Targeted, awaiting reports |

Measured on the author's TV:

| Model | File | Memory | Speed |
|---|---|---|---|
| SmolLM2 135M Instruct | Q4_K_M, ~101 MB | ~130–140 MB | ~2–4 tokens/s |
| SmolLM2 360M Instruct | Q4_K_M, ~258 MB | fits | not measured yet |
| Qwen2.5 0.5B Instruct | Q4_K_M, ~469 MB | needs more free storage (use USB) | not measured yet |

More background: [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md).

## Installation

### Requirements

- A **rooted** LG webOS TV with the [Homebrew Channel](https://github.com/webosbrew/webos-homebrew-channel)
- SSH access to the TV for the first install
- About 250 MB of free RAM for the smallest model

### Quick Start

1. Download `com.tk.localai_<version>_all.ipk` from the [latest release](../../releases/latest). `SHA256SUMS.txt` is attached for checking.
2. Install it on the TV:
   ```bash
   scp com.tk.localai_<version>_all.ipk root@TV_IP_ADDRESS:/tmp/
   ssh root@TV_IP_ADDRESS
   luna-send -i -f luna://com.webos.appInstallService/dev/install \
     '{"id":"com.tk.localai","ipkUrl":"/tmp/com.tk.localai_<version>_all.ipk","subscribe":true}'
   ```
   `ares-install` from the [webOS CLI](https://www.npmjs.com/package/@webos-tools/cli) works too.
3. Give the background service root permission once (needs the [Homebrew Channel](https://github.com/webosbrew/webos-homebrew-channel)):
   ```bash
   /media/developer/apps/usr/palm/services/org.webosbrew.hbchannel.service/elevate-service com.tk.localai.service
   ```
4. Open **YEREL**, choose a port (default 8884), then download a model on the **Models** tab.

Upgrading keeps your models, settings and API keys (`/home/root/llm`). Run step 3 again after each update: reinstalling resets the service permission. If the permission is missing, the app shows the command instead of starting.

### Using it from other devices

Turn on the **API** tab, create a key, then point any OpenAI-compatible client at the TV:

```bash
curl http://TV_IP_ADDRESS:8884/v1/chat/completions \
  -H "Authorization: Bearer sk-..." -H "Content-Type: application/json" \
  -d '{"messages":[{"role":"user","content":"Hello"}]}'
```

### Building from Source

Linux with `gcc/g++-arm-linux-gnueabi` (and `gcc/g++-aarch64-linux-gnu` for arm64), CMake, Go 1.22+, Node.js 20+:

```bash
git clone https://github.com/tolgakurtuluss/yerel-webos.git
cd yerel-webos
npm install -g @webos-tools/cli
ARCH=armv7 scripts/build-llama.sh    # pinned llama.cpp commit, static binary
ARCH=arm64 scripts/build-llama.sh    # optional
scripts/build-relay.sh
scripts/package.sh                   # → dist/com.tk.localai_<version>_all.ipk
```

## Contributing

Bugs, TV reports and ideas: [open an issue](../../issues). There are templates for [bug reports](../../issues/new?template=bug_report.yml) and [TV reports](../../issues/new?template=tv_report.yml).

- **Interface language:** copy a block in `app/lang.js`, translate it and set `_n`. CI fails if a key is missing. Phone page strings are in `app/ui/m.html`.
- **TV report:** include the TV model, webOS version, model file and the speed shown on the Diagnostics tab.

## Development

| Path | What |
|---|---|
| `app/` | TV app: `index.html` (UI), `lang.js` (translations), `ui/m.html` (phone page), `ui/tvcmd.js` (TV command phrases), `start.sh` |
| `service/` | Luna JS service that starts and stops the background service from the app |
| `relay/` | Go service: engine supervisor, model and storage manager, diagnostics, phone bridge, API |
| `scripts/` | build, package and UI smoke test scripts |
| `tests/` | UI smoke test and a fake engine used by it |

- The TV runs Chromium 68 (webOS 5): plain ES2017 and CSS, no flex `gap`, no `oklch`.
- `cd relay && go test ./...` and `scripts/ui-smoke.sh` run without a TV; CI runs both before packaging.
- Logs on the TV: `/home/root/llm/relay.log`, `server.log`, and `server.crash.log` after an engine crash.

## Release Process

1. Bump the version in `app/appinfo.json`, `relay/api.go` (`version`) and `app/index.html` (`VER`).
2. Describe it in `CHANGELOG.md`.
3. Push to `main`, then run the **build-ipk** workflow with `release_tag` = `v<version>` (or push the tag). CI builds both architectures, runs the tests and publishes the `.ipk`, source archives, `SHA256SUMS.txt` and `BUILD_INFO.txt`.

## Security

- Management endpoints answer only to the app on the TV and need a token that changes at every start. Web pages opened in the TV browser cannot read your keys or change settings.
- Network clients can use `/v1` and `/e/*` only when the API is turned on and they send a valid key. The phone page uses a one-time code from the QR.
- Traffic is plain HTTP and keys are stored on the TV in plain text (mode 0600). Use the API on a trusted network.

## Acknowledgements

- [llama.cpp](https://github.com/ggml-org/llama.cpp) (MIT), the inference engine.
- [Geist](https://github.com/vercel/geist-font) font (SIL OFL 1.1), [Hugeicons](https://hugeicons.com) free icons (MIT), [qrcode-generator](https://github.com/kazuhikoarase/qrcode-generator) (MIT).
- Colors from the shadcn/ui preset `b6tOz2I0x` (olive). Full list: [THIRD_PARTY.md](THIRD_PARTY.md).

## Disclaimer

YEREL is an independent project and is not affiliated with LG Electronics or Hugging Face. All trademarks belong to their owners. Models are downloaded at your request and each has its own license. Small models make mistakes; do not rely on their answers.

## License

[MIT](LICENSE). Models are not part of this repository.
