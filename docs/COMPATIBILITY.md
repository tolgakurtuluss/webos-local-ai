# Compatibility and the "native" question

## What is already native
The heavy parts are native binaries, not web code: `llama-server` (C++, static) and the `relay` (Go, static).
They do not depend on the TV's glibc or Chromium. The web app is only the UI layer.

## What can vary between webOS devices
| Layer | Risk | Mitigation in this repo |
|---|---|---|
| CPU architecture | 32-bit ARMv7 (most TVs, including 64-bit SoCs running a 32-bit userland), some arm64 | Both are built; `start.sh` chooses by `uname -m` and falls back to armv7 |
| Executing binaries | Needs root (or a jail-free service). Stock TVs without root cannot run them | None possible, see below |
| Luna JS service | Node version, jail permissions | The app shows the manual SSH command when the service cannot start |
| Chromium version | webOS 3.x ~Chromium 38, 4.x ~53, 5.x ~68, 6.x ~79, 22+ ~87+ | UI code is plain ES2017 + CSS without flex `gap`, `oklch`, `:focus-visible`; works on Chromium 68+. Older webOS (3.x/4.x) is not supported (needs transpiling) |
| RAM | 1 GB TVs leave ~250 MB | Device check and per-model fit labels |

## Should the UI be rewritten as a native (QML / NDK) app?
Probably not. A QML or NDK app does not remove the real constraints (root, architecture, RAM) and adds new ones:
the Qt version differs per firmware, native apps need the firmware's runtime libraries, and the toolchains are
tied to specific webOS releases. A web UI is the most portable layer across webOS versions, and the parts that
benefit from being native already are.

What would improve stability instead: more architectures (done: arm64), a transpile step if webOS 4.x support is
wanted, replacing the Luna JS service with a tiny native launcher, and testing on more TVs.

## Not possible without root
webOS apps from the store (and dev-mode apps without root) run in a jail and cannot start a background
process like `llama-server`. This project therefore targets rooted devices.

## Design preset
The look uses the decoded shadcn preset `b6tOz2I0x`: style `luma`, theme/base color `olive`, font `geist`,
icons `hugeicons`, default radius. The shadcn React components are not used (they need Tailwind v4 and a modern
browser); the olive palette tokens, Geist and Hugeicons are applied in plain CSS. `luma` component details are
approximated.
