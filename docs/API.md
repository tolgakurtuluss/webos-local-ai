# API

Enable it in the app: **API** tab → *Enable*. Then create a key per app. Base URL is shown on the tab,
for example `http://192.168.1.50:8884`. One request is processed at a time; others wait in the queue.

Authentication for network clients: `Authorization: Bearer sk-...` (or `X-API-Key: sk-...`).
Requests from the TV itself without a browser origin (for example `curl` over SSH) do not need a key; requests made by a web page on the TV do.

## OpenAI-compatible: `/v1/*`
Proxied to the running `llama-server` (chat completions with streaming, `GET /v1/models`, ...).
The `model` field is ignored, the model selected in the app is used.

```sh
curl http://TV_IP:8884/v1/chat/completions \
  -H "Authorization: Bearer sk-..." -H "Content-Type: application/json" \
  -d '{"messages":[{"role":"user","content":"Hello"}],"max_tokens":128}'
```
```python
from openai import OpenAI
client = OpenAI(base_url="http://TV_IP:8884/v1", api_key="sk-...")
r = client.chat.completions.create(model="local", messages=[{"role": "user", "content": "Hello"}])
print(r.choices[0].message.content)
```

## Custom endpoints: `POST /e/<name>`
Create them on the API tab: a name (`a-z`, `0-9`, `-`), a system prompt and an optional template where `{input}`
is replaced by the caller's text. Example: name `translate`, system prompt
*"Translate the user's text to English. Reply with the translation only."*, template `{input}`.

```sh
curl http://TV_IP:8884/e/translate -H "X-API-Key: sk-..." -d '{"input":"Merhaba dünya"}'
# {"slug":"translate","output":"Hello world","usage":{...}}
```
Optional body fields: `max_tokens` (16-2048), `temperature` (0-2). Non-streaming.

## Errors
Responses use `{"error": "<code>", "detail": "..."}`. Common codes: `unauthorized` (401), `api_disabled` (403),
`not_ready` (503, engine not running or still loading), `not_found` (404), `bad_req` (400), `upstream` (502).

## Phone page: `/m`, `/api/send`, `/api/phone/events`
These use the one-time code from the QR (`t`), not an API key. `POST /api/send` with `{"t": "...", "text": "..."}` sends a message to the TV and returns `{"ok": true, "id": <n>}`.
`GET /api/phone/events?t=...` is a Server-Sent Events stream: the first event is `{"type":"snap","msgs":[...]}` (the last 40 messages), then `{"type":"msg","msg":{...}}` whenever a message is added or a reply grows, `{"type":"clear"}` for a new chat and `{"type":"bye"}` when the code changes. At most 8 phones can listen at once.

### TV commands from the phone
`POST /api/phone/tv` with `{"t": "...", "text": "sesi kıs", "cmd": "vol_down", "arg": "", "n": 0}` runs one command from a fixed list (`volume`, `vol_up`, `vol_down`, `vol_set` with `n` 0–100, `mute`, `unmute`, `screen_off`, `screen_on`, `open` with an app or input name in `arg`). The page recognizes the phrase itself (`/tvcmd.js`). The answer is `{"ok": true, "res": {...}, "key": "..."}`, or `{"ok": false, "code": "not_found"}` when no app or input has that name (send it as a normal message then), `phone_off` when commands from the phone are turned off, or `failed`. Then `POST /api/phone/tv/done` with `{"t": "...", "key": "...", "reply": "Ses 6."}` adds the reply to the chat and shows it on the TV as a notification when YEREL is not on screen. Inside the app the same commands go to `POST /api/tv` (admin only).

## Not exposed to the network
Management endpoints (`/api/*` except the phone endpoints above, `/health`) answer only to the TV itself and need the admin token that the app reads at start (header `X-Yerel-Admin`). The token changes every time the background service starts.
