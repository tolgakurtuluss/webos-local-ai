<p align="center">
  <a href="docs/img/yerel-logo.png"><img src="docs/img/yerel-logo.png" width="160" alt="YEREL logosu"></a>
</p>

<p align="center">
  <a href="../../actions/workflows/build.yml"><img src="../../actions/workflows/build.yml/badge.svg" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/tolgakurtuluss/yerel-webos" alt="Lisans: MIT"></a>
  <a href="../../releases/latest"><img src="https://img.shields.io/github/v/release/tolgakurtuluss/yerel-webos" alt="Son sürüm"></a>
  <a href="../../releases"><img src="https://img.shields.io/github/downloads/tolgakurtuluss/yerel-webos/total" alt="İndirme"></a>
</p>

<h1 align="center">YEREL</h1>
<p align="center"><b>LG webOS televizyonlarda native çalışan yerel yapay zekâ asistanı.</b><br><a href="README.md">English</a> · Türkçe</p>

> [!NOTE]
> YEREL şimdilik tek bir TV'de denendi (ARMv7, 4 çekirdek, ~1.1 GB RAM). Diğer webOS TV'ler hedefleniyor ama henüz doğrulanmadı. Denersen lütfen [TV'ni bildir](../../issues/new?template=tv_report.yml).

> [!IMPORTANT]
> YEREL **root erişimli** bir TV gerektirir. Root olmadan bir webOS uygulaması yapay zekâ motoru gibi bir arka plan süreci başlatamaz.

| | | |
|:-:|:-:|:-:|
| [<img src="docs/screenshots/01-chat.png" alt="Sohbet">](docs/screenshots/01-chat.png)<br>Sohbet ve telefon QR'ı | [<img src="docs/screenshots/02-chat-reply.png" alt="Yanıt">](docs/screenshots/02-chat-reply.png)<br>TV'de üretilen yanıt | [<img src="docs/screenshots/03-models.png" alt="Modeller">](docs/screenshots/03-models.png)<br>Cihaz kontrolü ve modeller |
| [<img src="docs/screenshots/04-diagnostics.png" alt="Tanılama">](docs/screenshots/04-diagnostics.png)<br>Canlı tanılama | [<img src="docs/screenshots/06-api.png" alt="API">](docs/screenshots/06-api.png)<br>OpenAI uyumlu API | [<img src="docs/screenshots/07-settings.png" alt="Ayarlar">](docs/screenshots/07-settings.png)<br>Ayarlar |
| [<img src="docs/screenshots/08-engine-log.png" alt="Motor günlüğü">](docs/screenshots/08-engine-log.png)<br>Sistem komutu ve motor günlüğü | [<img src="docs/screenshots/05-diagnostics-idle.png" alt="Tanılama">](docs/screenshots/05-diagnostics-idle.png)<br>Bellek ve takas | [<img src="docs/screenshots/11-phone-client.jpg" alt="Telefon istemcisi">](docs/screenshots/11-phone-client.jpg)<br>Telefondaki bir uygulamadan kullanım |

## Neden

Akıllı TV'lerin işlemcisi ve belleği günün büyük kısmında boşta durur. YEREL küçük bir dil modelini doğrudan TV'nin içine koyar: [llama.cpp](https://github.com/ggml-org/llama.cpp) statik bir ARM ikili dosyası olarak derlenir ve onu yöneten küçük bir Go servisiyle birlikte TV'nin işlemcisinde native çalışır. Hiçbir şey bir bulut servisine gönderilmez, kurulumdan sonra bilgisayar gerekmez.

Kumandayla sohbet edebilir, QR kodu okutup telefondan yazabilir ya da ağındaki diğer cihazların TV'yi küçük, OpenAI uyumlu bir model sunucusu olarak kullanmasına izin verebilirsin.

## Özellikler

- **Native yapay zekâ motoru:** ARMv7 (NEON) ve arm64 için statik `llama-server`, açılışta otomatik seçilir.
- **Kumandaya uygun sohbet:** akan yanıtlar, öneriler, yeniden açılışta korunan geçmiş. Magic Remote imleci olmadan, düz kumandanın yön tuşlarıyla da kullanılır.
- **Telefondan sohbet:** Sohbet sekmesindeki QR kodu okut, yaz ya da dikte et, yanıtları telefonda canlı oku. Modeli yine TV çalıştırır.
- **TV komutları:** sohbete ya da telefona "sesi kıs", "sesi 20 yap", "YouTube'u aç", "HDMI 2'ye geç" veya "ekranı kapat" yaz, TV yapsın. Ayarlar'dan kapatılabilir.
- **SSH'sız model yöneticisi:** işlemci, RAM ve depolamayı kontrol eder, cihaza uyan GGUF modelleri önerir, Hugging Face'ten SHA-256 doğrulamalı ve kaldığı yerden devam eden indirme yapar, herhangi bir GGUF deposunda arar, model siler.
- **USB depolama:** iç bellek yetmediğinde modelleri USB bellekte tut.
- **Tanılama:** çekirdek bazlı işlemci, bellek ve takas, model süreci kullanımı, sıcaklık, yanıt hızı.
- **Diğer uygulamalar için API:** OpenAI uyumlu `/v1`, API anahtarları ve kendi uç noktaların (`POST /e/<ad>`). Ayrıntı: [docs/API.md](docs/API.md).
- **5 dilde arayüz:** English, Türkçe, Deutsch, Français, Español.
- **Ayakta kalır:** motor çökerse yeniden başlatılır; istersen TV açılınca kendiliğinden başlar (Homebrew Channel).
- **Gizlilik odaklı:** telemetri yok. İnternet sadece senin seçtiğin modelleri indirmek için kullanılır.

## Desteklenen donanım

| TV | Durum |
|---|---|
| LG webOS TV, ARMv7 4 çekirdek, ~1.1 GB RAM (geliştiricinin TV'si) | Çalışıyor |
| Diğer root'lu LG webOS TV'ler, ARMv7 veya arm64 | Hedefleniyor, bildirim bekleniyor |

Geliştiricinin TV'sinde ölçülen:

| Model | Dosya | Bellek | Hız |
|---|---|---|---|
| SmolLM2 135M Instruct | Q4_K_M, ~101 MB | ~130–140 MB | ~2–4 token/sn |
| SmolLM2 360M Instruct | Q4_K_M, ~258 MB | sığıyor | henüz ölçülmedi |
| Qwen2.5 0.5B Instruct | Q4_K_M, ~469 MB | daha fazla boş depolama gerekir (USB kullan) | henüz ölçülmedi |

Daha fazla bilgi: [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md).

## Kurulum

### Gereksinimler

- [Homebrew Channel](https://github.com/webosbrew/webos-homebrew-channel) kurulu, **root'lu** bir LG webOS TV
- İlk kurulum için TV'ye SSH erişimi
- En küçük model için yaklaşık 250 MB boş RAM

### Hızlı başlangıç

1. `com.tk.localai_<sürüm>_all.ipk` dosyasını [son sürümden](../../releases/latest) indir. Kontrol için `SHA256SUMS.txt` ekli.
2. TV'ye kur:
   ```bash
   scp com.tk.localai_<sürüm>_all.ipk root@TV_IP_ADRESI:/tmp/
   ssh root@TV_IP_ADRESI
   luna-send -i -f luna://com.webos.appInstallService/dev/install \
     '{"id":"com.tk.localai","ipkUrl":"/tmp/com.tk.localai_<sürüm>_all.ipk","subscribe":true}'
   ```
   [webOS CLI](https://www.npmjs.com/package/@webos-tools/cli) içindeki `ares-install` de çalışır.
3. Arka plan servisine bir kez root yetkisi ver ([Homebrew Channel](https://github.com/webosbrew/webos-homebrew-channel) gerekir):
   ```bash
   /media/developer/apps/usr/palm/services/org.webosbrew.hbchannel.service/elevate-service com.tk.localai.service
   ```
4. **YEREL**'i aç, bir port seç (varsayılan 8884), sonra **Modeller** sekmesinden bir model indir.

Güncelleme modelleri, ayarları ve API anahtarlarını korur (`/home/root/llm`). Her güncellemeden sonra 3. adımı tekrarla, çünkü yeniden kurulum servis yetkisini sıfırlar. Yetki eksikse uygulama başlamak yerine bu komutu gösterir.

### Başka cihazlardan kullanma

**API** sekmesini aç, bir anahtar oluştur ve OpenAI uyumlu herhangi bir istemciyi TV'ye yönlendir:

```bash
curl http://TV_IP_ADRESI:8884/v1/chat/completions \
  -H "Authorization: Bearer sk-..." -H "Content-Type: application/json" \
  -d '{"messages":[{"role":"user","content":"Merhaba"}]}'
```

### Kaynaktan derleme

`gcc/g++-arm-linux-gnueabi` (arm64 için `gcc/g++-aarch64-linux-gnu`), CMake, Go 1.22+ ve Node.js 20+ kurulu bir Linux:

```bash
git clone https://github.com/tolgakurtuluss/yerel-webos.git
cd yerel-webos
npm install -g @webos-tools/cli
ARCH=armv7 scripts/build-llama.sh    # sabitlenmiş llama.cpp sürümü, statik ikili
ARCH=arm64 scripts/build-llama.sh    # isteğe bağlı
scripts/build-relay.sh
scripts/package.sh                   # → dist/com.tk.localai_<sürüm>_all.ipk
```

## Katkı

Hata, TV bildirimi ve fikirler için [issue aç](../../issues). [Hata bildirimi](../../issues/new?template=bug_report.yml) ve [TV bildirimi](../../issues/new?template=tv_report.yml) şablonları var.

- **Arayüz dili:** `app/lang.js` içinde bir bloğu kopyala, çevir ve `_n` alanını doldur. Eksik anahtar olursa CI hata verir. Telefon sayfasının metinleri `app/ui/m.html` içinde.
- **TV bildirimi:** TV modeli, webOS sürümü, model dosyası ve Tanılama sekmesindeki hızı ekle.

## Geliştirme

| Klasör | İçerik |
|---|---|
| `app/` | TV uygulaması: `index.html` (arayüz), `lang.js` (çeviriler), `ui/m.html` (telefon sayfası), `ui/tvcmd.js` (TV komutu kalıpları), `start.sh` |
| `service/` | Arka plan servisini uygulamadan başlatıp durduran Luna JS servisi |
| `relay/` | Go servisi: motor yöneticisi, model ve depolama yönetimi, tanılama, telefon köprüsü, API |
| `scripts/` | derleme, paketleme ve arayüz duman testi betikleri |
| `tests/` | arayüz duman testi ve onun kullandığı sahte motor |

- TV'de Chromium 68 çalışır (webOS 5): düz ES2017 ve CSS, flex `gap` ve `oklch` yok.
- `cd relay && go test ./...` ve `scripts/ui-smoke.sh` TV olmadan çalışır; CI ikisini de paketlemeden önce çalıştırır.
- TV'deki günlükler: `/home/root/llm/relay.log`, `server.log`, motor çökerse `server.crash.log`.

## Sürüm yayınlama

1. Sürümü `app/appinfo.json`, `relay/api.go` (`version`) ve `app/index.html` (`VER`) içinde artır.
2. `CHANGELOG.md` dosyasına yaz.
3. `main`'e gönder, sonra **build-ipk** iş akışını `release_tag` = `v<sürüm>` ile çalıştır (ya da etiketi gönder). CI iki mimariyi derler, testleri çalıştırır ve `.ipk`, kaynak arşivleri, `SHA256SUMS.txt` ve `BUILD_INFO.txt` dosyalarını yayınlar.

## Güvenlik

- Yönetim uç noktaları sadece TV'deki uygulamaya yanıt verir ve her açılışta değişen bir anahtar ister. TV tarayıcısında açılan web sayfaları anahtarlarını okuyamaz, ayarları değiştiremez.
- Ağdaki istemciler `/v1` ve `/e/*` adreslerini yalnızca API açıkken ve geçerli bir anahtarla kullanabilir. Telefon sayfası QR'daki tek seferlik kodu kullanır.
- Trafik düz HTTP'dir ve anahtarlar TV'de düz metin olarak saklanır (0600). API'yi güvendiğin bir ağda kullan.

## Teşekkürler

- Çıkarım motoru [llama.cpp](https://github.com/ggml-org/llama.cpp) (MIT).
- [Geist](https://github.com/vercel/geist-font) yazı tipi (SIL OFL 1.1), [Hugeicons](https://hugeicons.com) ücretsiz ikonları (MIT), [qrcode-generator](https://github.com/kazuhikoarase/qrcode-generator) (MIT).
- Renkler shadcn/ui preset'i `b6tOz2I0x`'ten (olive). Tam liste: [THIRD_PARTY.md](THIRD_PARTY.md).

## Sorumluluk reddi

YEREL bağımsız bir projedir; LG Electronics veya Hugging Face ile bağlantılı değildir. Tüm ticari markalar sahiplerine aittir. Modeller senin isteğinle indirilir ve her birinin kendi lisansı vardır. Küçük modeller hata yapar, yanıtlarına güvenme.

## Lisans

[MIT](LICENSE). Modeller bu deponun parçası değildir.
