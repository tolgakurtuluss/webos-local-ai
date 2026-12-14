# YEREL

**LG webOS TV'ler için yerel yapay zekâ**

LG webOS televizyonunun **içinde** küçük bir dil modeli çalıştırır. TV'den, telefondan (QR kod) ya da ağdaki
diğer uygulamalardan (OpenAI uyumlu API) sohbet edebilirsin. Her şey yerelde çalışır, bulut yok.

[English README](README.md)

<img src="app/logo.svg" width="96" alt="logo">

## Ekran görüntüleri
Gerçek bir TV'den (ARMv7, ~1.1 GB RAM) SmolLM2 135M ile alındı.

### Sohbet: başlangıç ekranı
Hızlı başlangıç önerileri ve telefondan yazmak için QR kartı.

<img src="docs/screenshots/01-chat.png" width="720" alt="Sohbet başlangıç ekranı">

### Sohbet: akan yanıt
Doğrudan TV'nin kendisinde üretilen bir yanıt.

<img src="docs/screenshots/02-chat-reply.png" width="720" alt="Sohbet yanıtı">

### Modeller: cihaz kontrolü ve öneriler
Cihaz kontrolü ve bu TV'ye uyan modeller, indirme düğmeleriyle.

<img src="docs/screenshots/03-models.png" width="720" alt="Modeller sekmesi">

### Tanılama: canlı işlemci, bellek ve model süreci
Çekirdek bazlı işlemci, bellek/takas, süreç kullanımı, sıcaklık ve üretim hızı (burada 4.1 token/sn).

<img src="docs/screenshots/04-diagnostics.png" width="720" alt="Tanılama sekmesi">

### Tanılama: başka bir örnek
Aynı sekme, 1.9 token/sn'de.

<img src="docs/screenshots/05-diagnostics-idle.png" width="720" alt="Tanılama sekmesi, ikinci örnek">

### API: OpenAI uyumlu uç nokta ve anahtarlar
Ağ erişimini aç, anahtar oluştur ve hazır isteği kopyala (bu görüntüde anahtar gizlendi).

<img src="docs/screenshots/06-api.png" width="720" alt="API sekmesi">

### Ayarlar: dil, servis, port ve parametreler
Dil (5 dil), ayarlanabilir portlu arka plan servisi, yapay zekâ motoru denetimleri ve parametreler.

<img src="docs/screenshots/07-settings.png" width="720" alt="Ayarlar sekmesi">

### Ayarlar: sistem komutu ve motor günlüğü
Sistem komutu ve her istek için istem/üretim hızlarını gösteren motor günlüğü.

<img src="docs/screenshots/08-engine-log.png" width="720" alt="Ayarlar, sistem komutu ve motor günlüğü">

### TV'yi başka bir cihazdan kullanma
TV'nin OpenAI uyumlu uç noktasına bağlanmış bir Android sohbet istemcisi ve TV'de çalışan modelle bir konuşma.

<img src="docs/screenshots/09-client-server-setup.jpg" width="300" alt="İstemci uygulaması sunucu ayarı"> <img src="docs/screenshots/10-client-chat.jpg" width="300" alt="İstemci uygulaması sohbet">

## Özellikler
- **Cihazda LLM**: ARMv7 (NEON) için derlenmiş `llama.cpp`, webOS `.ipk` olarak paketlenmiş.
- **Kumandaya uygun sohbet arayüzü**, akan yanıtlar ve token/sn göstergesi.
- **Telefonla yaz**: Sohbet sekmesindeki QR'ı okut, telefondan yaz ya da dikte et.
- **Modeller sekmesi**: cihaz kontrolü (işlemci, RAM, depolama), cihaza uygun önerilen modeller, ilerleme
  çubuklu ve sha256 doğrulamalı indirme, silme ve Hugging Face'te GGUF model arama. SSH gerekmez.
- **Tanılama sekmesi**: model yanıt üretirken canlı işlemci (çekirdek bazlı), bellek/takas, süreç kullanımı, sıcaklık.
- **API sekmesi**: diğer cihazlar için OpenAI uyumlu `/v1`, API anahtarları ve özel uç noktalar (`POST /e/<ad>`).
  Ayrıntı: [docs/API.md](docs/API.md).
- **Görünüm**: shadcn preset `b6tOz2I0x` tasarım değerleri (olive, Geist, Hugeicons), çevrimdışı paketli.
- **USB depolama**: TV'nin iç belleği yetmezse modelleri USB bellekte tut.
- **Kaldığı yerden indirme** ve yeniden açılışta korunan **sohbet geçmişi**.
- **TV açılınca başlat** (isteğe bağlı, Homebrew Channel gerekir).
- **Ayarlar**: dil (Türkçe, English, Deutsch, Français, Español), port, bağlam uzunluğu, iş parçacığı,
  yanıt uzunluğu, sistem komutu, motor günlüğü.
- **Kurulumdan sonra SSH yok**: küçük bir Luna servisi arka plan sunucusunu uygulamadan başlatır/durdurur.

## Gereksinimler
- **Root erişimli** ve dev `.ipk` kurabilen bir LG webOS TV (ör. Developer Mode).
- NEON destekli ARMv7 (CI arm64 sürümünü de üretir, test edilmedi). Bkz. [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md). En küçük önerilen model için yaklaşık 250 MB boş RAM gerekir.
- Yazar ~1.1 GB RAM'li bir webOS TV'de SmolLM2-135M ile denedi. 0.4.0 özellikleri yeni ve daha az test edildi.
  Sorun bildirirken TV modelini ve Ayarlar'daki günlüğü ekle.

## Kurulum
1. `.ipk` dosyasını [Releases](../../releases) sayfasından indir (GitHub Actions üretir) ya da kendin derle.
2. TV'ye kopyala ve kur:
   ```sh
   scp com.tk.localai_*_all.ipk root@TV_IP:/tmp/
   luna-send -i -f luna://com.webos.appInstallService/dev/install \
     '{"id":"com.tk.localai","ipkUrl":"/tmp/com.tk.localai_0.6.0_all.ipk","subscribe":true}'
   ```
3. **YEREL** uygulamasını aç. İlk açılışta port seç (varsayılan 8884), sonra Modeller sekmesinden model indir.

Uygulama servisini başlatamazsa SSH ile bir kez çalıştırılacak komutu gösterir:
`sh /media/developer/apps/usr/palm/applications/com.tk.localai/start.sh start 8884`.

## 0.5.0 ve öncesinden yükseltme
Uygulama kimliği 0.5.1'de `com.tk.localai` olarak değişti. Ayrı bir uygulama olarak kurulur, modeller ve ayarlar
(`/home/root/llm`) korunur. İlk açılışta port yeniden sorulur ve eski arka plan servisi yenisiyle değiştirilir.
Sonra eski uygulamayı kaldırabilirsin:
`luna-send -i -f luna://com.webos.appInstallService/dev/remove '{"id":"<old-app-id>","subscribe":true}'`.

## Derleme
Ubuntu (ya da CI) üzerinde `gcc-arm-linux-gnueabi`, `g++-arm-linux-gnueabi`, `cmake`, Go 1.22+, Node 20+ gerekir.
```sh
npm install -g @webos-tools/cli
ARCH=armv7 scripts/build-llama.sh   # statik llama-server (sabitlenmiş llama.cpp sürümü); 64-bit için ARCH=arm64
scripts/build-relay.sh   # Go relay + API sunucusu
scripts/package.sh       # dist/com.tk.localai_<sürüm>_all.ipk
```
`.github/workflows/build.yml` aynı işi her push'ta yapar ve etiketli sürümlere `.ipk` ekler.

## Dil ekleme
`app/lang.js` içinde bir bloğu kopyala, değerleri çevir ve `_n` alanına dilin adını yaz. CI her dilin `en`
anahtarlarının hepsini içerdiğini denetler. Telefon sayfasının metinleri `app/ui/m.html` içindedir.

## Güvenlik notları
- Relay tüm arayüzlerde dinler (telefon sayfası ve API için gerekli). Yönetim uç noktalarına ve sohbet
  motoruna yalnızca TV'nin kendisi erişir. Ağdaki istemciler `/v1` ve `/e/*` adreslerini yalnızca API açıkken
  ve geçerli anahtarla kullanabilir.
- API anahtarları `/home/root/llm/api.json` içinde düz metin olarak saklanır (0600). Trafik düz HTTP'dir,
  yalnızca güvendiğin ağda kullan.

## Yol haritası
Uzaktan mikrofon girişi ve asistandan LG (Luna) servislerini tetikleme.

## Lisans
MIT, bkz. [LICENSE](LICENSE) ve [THIRD_PARTY.md](THIRD_PARTY.md). Modellerin kendi lisansları vardır.
