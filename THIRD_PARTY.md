# Third-party components

| Component | Use | License |
|---|---|---|
| [llama.cpp](https://github.com/ggml-org/llama.cpp) | Inference engine (`llama-server`), built from source in CI | MIT |
| [qrcode-generator](https://github.com/kazuhikoarase/qrcode-generator) (`app/qr.js`) | QR code rendering | MIT |
| Mozilla CA bundle (`relay/ca.pem`) | TLS roots for model downloads when the TV has no usable system store | MPL-2.0 |
| [Geist](https://github.com/vercel/geist-font) (`app/ui/fonts`) | UI font | OFL-1.1 |
| [Hugeicons Free](https://hugeicons.com) (`app/icons.js`) | UI icons | MIT |
| [shadcn/ui](https://ui.shadcn.com) preset `b6tOz2I0x` | Design tokens only (colors, radius, font choice); no shadcn code is shipped | MIT |
| [webOS CLI](https://github.com/webos-tools/cli) | Build-time packaging only | Apache-2.0 |

**Models are not part of this repository.** They are downloaded from Hugging Face at the user's request,
and each model has its own license (for example Apache-2.0 for SmolLM2 and Qwen2.5, Gemma Terms of Use,
Llama Community License). Check a model's license before using it.
