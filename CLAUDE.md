# Foreign7 — Proje Durumu ve Kurallar

> **Claude için:** Bu dosya projenin hafızası. Her oturumun başında oku. Anlamlı her değişiklikten
> sonra (yeni özellik, karar, kurulum değişikliği, açık kalan iş) **"Mevcut durum"**,
> **"Yol haritası"** ve **"Oturum günlüğü"** bölümlerini güncelle. Yarım kalan işi de buraya yaz,
> başka bir oturum kaldığı yerden devam edebilsin.

## Amaç

Kullanıcı İngilizce öğreniyor. Video izlerken ya da yazı okurken bilmediği kelimeyi kopyalayıp
çeviriye yapıştırmak zahmetli, ayrıca baktığı kelimeyi hemen unutuyor. Foreign7 bunu hızlandırıyor:
herhangi bir yerde kelimeyi seçip kısayola basınca Cambridge'deki İngilizce tanımı görüyor ve
kelime kaydediliyor. Felsefe: **İngilizceyi İngilizceyle öğrenmek.** Türkçe karşılık var ama
gizli; sadece göz butonuyla açılıyor.

## Kurallar (her zaman uy)

1. **Dil:** Bu dosya hariç **her şey İngilizce**: kod, yorumlar, docstring'ler, arayüz metinleri,
   README'ler, commit mesajları. Kullanıcıyla sohbet Türkçe.
2. **Python stili:** 2 boşluk girinti, satır uzunluğu 100 (`desktop/ruff.toml`). Python
   değiştirdikten sonra şunu çalıştır:
   `desktop/.venv/bin/ruff format desktop/src && desktop/.venv/bin/ruff check desktop/src`.
   Kökteki `.editorconfig` de 2 boşluk diyor.
   **Go stili:** `gofmt` (sekme; `.editorconfig`'te `[*.go]` tab). Go değiştirdikten sonra
   `cd api && make vet && make test` çalıştır. SQL değişince `make generate` (sqlc), üretilen
   `internal/store/` elle düzenlenmez.
3. **Makine temiz kalmalı:**
   - Kullanıcının global Python'u `~/.venv` (fish'te varsayılan). **Buraya proje paketi kurma.**
     Her şey projeye özel venv'e (`desktop/.venv`) gider.
   - Sisteme yazılan her dosya `desktop/install.sh`'in başında listelenmeli ve
     `desktop/uninstall.sh` onu silmeli. Yeni bir dosya ya da konum eklersen iki betiği de güncelle.
   - pip önbellek kullanmasın (`PIP_NO_CACHE_DIR=1`, install.sh böyle yapıyor).
   - API geliştirme için yerelde podman, `podman-compose` (pacman, kullanıcı kurdu;
     `sudo pacman -Rns podman-compose` ile kalkar) ve sistem Go'su kullanılır (Go önbelleği
     standart `~/go`, `~/.cache/go-build`). Container'lar `api/compose.yaml`'da; `make clean`
     container'ları, volume'u, `localhost/foreign7-api:dev` imajını ve build ara imajlarını siler
     (doğrulandı, iz kalmıyor). Temel imajlar (`postgres:19`, `sqlc/sqlc:1.31.1`,
     `golang:1.27-trixie`) silinmez. Geçici araç imajlarını (ör. actionlint) kullandıktan sonra
     `podman rmi` ile sil.
   - Sistem paketi (pacman) gerekirse kullanıcıya sor; sudo'yu kullanıcı çalıştırıyor. Kaldırma
     komutunu da söyle (`sudo pacman -Rns <paket>`).
4. **Tema:** Elle renk, stil ya da font yazılmaz. Uygulama sistem Qt'si (pacman `pyside6`) ile
   çalışır, Plasma'nın platform temasını (Breeze, renkler, ikonlar) kendiliğinden alır. Renkler
   `palette(...)` ya da `QPalette` rollerinden gelir. Uygulamaya özel tek renkler CEFR seviye
   rozetleri (`ui/word_view.py: LEVEL_COLORS`).
5. **Git:**
   - **Commit:** Mantıklı noktalarda (bir iş bitince, çalışır durumdayken) sormadan at. Mesajlar
     İngilizce, sonunda attribution satırı.
   - **Push:** Kullanıcı açıkça "push at" demeden **asla push etme**. Force push hiç yok.
6. **Monorepo:** Kökte `desktop/` ve `api/` (Go, VDS'te) var. İleride `mobile/` (Flutter) gelecek.
   - `old/`: Projenin **önceki sürümü** (Go TUI). Sadece arşiv olarak duruyor; geçmişi (16 commit)
     merge commit `0657bde` ile korunuyor. **Bakma, örnek alma, değiştirme.** Kullanıcı gerektiğinde
     hangi kısmın örnek alınacağını kendisi söyleyecek. Yeni kod ve betikler `old/` yokmuş gibi
     davranır (ortak klasörler vs. için özel durum yazılmaz).
   - Git: `origin` = `git@github.com:ichbinbekir/foreign7.git`, branch `master` (GitHub'daki
     varsayılan branch).
7. **Cambridge içeriği ve lisans:** Kod MIT lisanslı (`LICENSE`, sahibi "ichbinbekir"). Lisans
   metnine dokunma; Cambridge uyarısı `docs/README.md` ("Dictionary content") ve
   `desktop/README.md` içinde. Kurallar:
   - Repoya Cambridge verisi koyma: tam HTML sayfaları, sözlük dökümleri, toplu çekilmiş veri yok.
     Test gerekiyorsa küçük, elle hazırlanmış HTML parçaları kullan.
   - Sözlük içeriğini her istemci **kendisi** çeker, sadece kullanıcı bir kelimeye bakınca.
     Toplu tarama ya da önceden indirme yok.
   - **API (`api/`) Cambridge'den veri çekip dağıtmamalı** (bu yeniden dağıtım olur).
     API sadece kullanıcının kelime listesini, notlarını ve tekrar ilerlemesini senkronize eder.
     Tanımlar her cihazda yerel olarak çekilir ve önbelleğe alınır. Merkezi içerik gerekirse
     Cambridge'in lisanslı API'si değerlendirilmeli.
   - Cambridge logosu ve markası kullanılmaz.

## Mevcut durum (2026-11-26)

### Çalışan (desktop v0.1)
- **Meta+S**: Seçili metni (Wayland primary selection, Ctrl+C gerekmiyor) okuyor, pencereyi öne
  getiriyor, Cambridge'de arıyor, kaydediyor. Daha önce kaydedilen kelime internete çıkmadan
  DB'den açılıyor ve `lookups` sayacı artıyor.
- **Kelime kartı**: Başlık ve tüm CEFR seviyeleri, her giriş için sözcük türü, dilbilgisi, UK/US
  IPA ve ses butonu. Her anlam için: seviye rozeti, konu başlığı (guideword), dilbilgisi ve üslup
  etiketleri, kalıp (phrase), tanım ve en fazla 3 örnek.
- **Göz butonu / T tuşu**: Cambridge İngilizce–Türkçe sözlüğünden gelen karşılıkları açıp kapatıyor.
- Çekimli kelimede temel hale bağlantı ("ran" → "run"). Bulunamayan kelimede Cambridge önerileri.
- **Ana pencere**: Arama kutusu (Enter yeni arama yapar, yazmak listeyi filtreler), solda kayıtlı
  kelimeler (kelime, seviye, eklenme tarihi), sağ tık menüsünde "Refresh from Cambridge" ve
  "Delete". Kapatınca gizleniyor, Ctrl+Q çıkıyor.
- Tek kopya çalışıyor. CLI: `foreign7 [word] | --selection | --background | --quit`.
- Arayüz İngilizce.

- **Kurulu ve kullanımda.** Sistem `pyside6` (pacman) + `desktop/.venv` (`--system-site-packages`,
  editable, `[dev]` ile ruff). Native görünüm doğrulandı: style `breeze`, ikonlar `breeze-dark`,
  font Noto Sans. Ekran görüntüleri `docs/screenshot{1,2,3}.png`.
- Kullanıcı Meta+S'yi kendi kullanıyor; DB'de kendi kelimeleri var ("terminal", "designed").
  **Kullanıcının DB'sine test kaydı bırakma.** Test için geçici DB kullan (bkz. "Komutlar").

### Yarım kalan / doğrulanmamış
- [x] PySide6 kurulumu. Not: Arch'ta `pacman -S` tek başına kısmi güncelleme yapıp PySide6'yı
      bozdu (`undefined symbol ... Qt_6`, qt6-base 6.12.0 / pyside6 6.12.1'e göre derlenmiş).
      Çözüm `sudo pacman -Syu`. Benzer hatada önce bunu kontrol et.
- [x] Native Breeze görünümü doğrulandı.
- [x] Meta+S zinciri, gerçek oturumda DBus `invokeShortcut` ile test edildi ve kullanıcı da fiilen
      kullanıyor.
- [x] Wayland'de pencere arkadayken öne gelme (`MainWindow.bring_to_front`, hide+show hilesi):
      kullanıcı doğruladı, düzgün çalışıyor.
- [x] Telaffuz sesleri (`ffplay`): kullanıcı doğruladı, çalışıyor.

### API (v0.1, `api/`)
- Go 1.27, `net/http` (Go 1.22+ yönlendirmesi), PostgreSQL 19, pgx v5.11, sqlc 1.31.1,
  golang-jwt/jwt v5.3.1.
- Uç noktalar: `GET /healthz`, `GET /v1/me`, `GET /v1/words?since=N&limit=M`,
  `GET|PUT|DELETE /v1/words/{word}`. Ayrıntı `api/README.md`'de.
- CLI: `foreign7-api serve|migrate|user add|user list|user delete [--yes]|token add|token list|
  token revoke|version`. Yönetim komutları `cmd/foreign7-api/admin.go`'da.
- Gerekli ortam değişkenleri: `DATABASE_URL`, `JWT_SECRET` (en az 32 bayt; `serve`, `user add`,
  `token add` için).
- **Ayarlar `.env`'de (kullanıcı isteği, `joho/godotenv` v1.5.1):** `api/.env.example` repoda
  (şablon, geliştirme için güvensiz JWT_SECRET içerir), `api/.env` gitignore'da; `make` ilk
  çalışınca şablondan kopyalar. API başlarken çalışma klasöründeki `.env`'yi okur; gerçek ortam
  değişkenleri önce gelir, `.env` yoksa sessizce geçer (imajda `.env` yok). `compose.yaml` ve
  Makefile (`-include .env` + `export`) aynı dosyayı kullanır.
- **Compose (`api/compose.yaml`, kullanıcı isteği):** `postgres` (19, healthcheck, volume
  `pgdata`, `dev/initdb/01-test-database.sql` ilk açılışta `foreign7_test`'i oluşturur) ve `api`
  (Dockerfile'dan build, `VERSION` arg, postgres sağlıklı olunca başlar). `docker compose` ile de
  uyumlu. podman-compose 1.6.0'da `up --wait` çalışıyor (çıktıdaki `-1` satırları zararsız).
  - `podman compose exec` TTY açar, çıktı `\r\n` ile biter. Token'ı betikte yakalarken `-T` kullan,
    yoksa başlıkta `\r` kalır ve Go 400 döner.
- **Makefile artık sadece kısayol:** `help`, `.env`, `generate`, `check-generated`, `fmt`, `vet`,
  `db`, `test`, `run`, `up`, `down`, `logs`, `clean`.
- **Kullanıcı / token modeli (kullanıcıya açıklandı):** Kullanıcı = kişi/hesap, kelimeler
  kullanıcıya bağlı. Her token tek bir kullanıcıya ait, kullanıcı başına çok token olabilir
  (pratikte cihaz başına bir; `label` sadece not). Ayrı cihaz tablosu yok, gerekirse eklenir.
- Testler: birim (auth) ve gerçek PostgreSQL'e karşı 7 entegrasyon testi; hepsi geçiyor.
- İmaj: `scratch` tabanlı, yaklaşık 11 MB, UID 65532. amd64 ve arm64 için yerelde podman ile
  derlendi. Container içinde uçtan uca curl testi yapıldı.
- CI: `.github/workflows/api.yml` (test işi + GHCR'a image işi). İlk çalışma (`37ef347`)
  **başarılı**. `3715bfc` (JWT + compose + godotenv) de başarılı; `ghcr.io/ichbinbekir/foreign7-api:latest`
  artık JWT'li sürüm. Kullanıcının yerelde çektiği `:latest` eski (JWT öncesi) olabilir. Çalışmaları görmek için:
  `curl -s "https://api.github.com/repos/ichbinbekir/foreign7/actions/runs?per_page=3"`. İlk çalışmada kontrol edilecekler: `sqlc-dev/setup-sqlc@v5`
  girdisi (`sqlc-version`), `postgres:19` servis imajı, GHCR paket görünürlüğü (ilk push'ta
  private olabilir; paket ayarlarından public/repoya bağlı yapılabilir).
- Henüz **istemci yok**: desktop API'ye bağlanmıyor. Sıradaki adım desktop'a senkronizasyon
  eklemek (bkz. Yol haritası).

## Teknik kararlar ve nedenleri

- **Neden PySide6 (sistem paketi):** KDE ile en iyi entegrasyon (tray, DBus, tema). pip'teki
  PySide6 kendi Qt kopyasını getiriyor, KDE Breeze stilini ve platform temasını yükleyemiyor; bu
  yüzden sadece Fusion görünüyordu. Çözüm: pacman `pyside6` + `--system-site-packages` venv.
  `pyproject.toml`'da PySide6 bilerek bağımlılık olarak yazılmadı.
- **Seçili metin:** `wl-paste --primary` (`selection.py`). Wayland'de Qt, odakta değilken panoyu
  okuyamıyor. wl-paste data-control protokolüyle okuyabiliyor. `normalize()` kenar noktalamasını
  temizliyor, küçük harfe çeviriyor, 5 kelime / 60 karakterden uzunsa reddediyor.
- **Global kısayol:** KDE KGlobalAccel, DBus üzerinden `jeepney` ile (`shortcuts.py`). PySide6
  QtDBus `ai` (int dizisi) tipini doğru gönderemiyor, o yüzden jeepney kullanılıyor.
  - `doRegister(as)`, ardından `setShortcut(as, ai, u)` iki kez: önce `SetPresent|IsDefault`
    (2|8), sonra `SetPresent` (kullanıcı kısayolu değiştirdiyse onu korur).
  - Basma sinyali: `/component/foreign7` üzerindeki
    `org.kde.kglobalaccel.Component.globalShortcutPressed`. Arka planda bir thread dinliyor,
    Qt sinyaliyle GUI thread'ine aktarıyor.
  - Test: `qdbus6 org.kde.kglobalaccel /component/foreign7 org.kde.kglobalaccel.Component.invokeShortcut lookup-selection`
  - Kayıt silme: `qdbus6 org.kde.kglobalaccel /kglobalaccel org.kde.KGlobalAccel.unregister foreign7 lookup-selection`
    `kglobalshortcutsrc`'deki `[foreign7]` grubunu da siliyor (test edildi).
  - Bileşen kimliği `foreign7`, eylem `lookup-selection`.
- **Tek kopya / IPC:** `QLocalServer("foreign7-<uid>")`. Komutlar: `show`, `lookup <word>`,
  `selection`, `quit`, `noop`.
- **Cambridge (`cambridge.py`):** Resmi API yok, HTML parse ediliyor (bs4 + lxml).
  - URL: `/search/direct/?datasetsearch={english|english-turkish}&q=...`. Çekimli halleri de
    yönlendiriyor. İki istek paralel atılıyor. Tarayıcı User-Agent'ı gerekli.
  - Sözlük önceliği: `cald4` (Advanced Learner's), sonra `cacd`, sonra `cbed`. Yönlendirilen URL
    `/spellcheck/` içeriyorsa kelime bulunamamıştır; öneriler `ul.hul-u li.lbt a` içinde.
  - Seçiciler: girişler `.entry-body__el`; anlamlar `.def-block`; seviye `.ddef_h .epp-xref`;
    tanım `.def`; örnekler `.def-body .examp .eg`; guideword `.dsense` içinde `.dsense_gw span`;
    IPA `.uk/.us.dpron-i .ipa`; ses `source[type=audio/mpeg]`.
  - Türkçe: `data-id="cldtr"`, `.def-body > .trans`. Anlamları İngilizce sözlükle birebir
    eşleşmiyor, ayrı liste olarak gösteriliyor.
  - Tanım ve örneklerde `get_text("")` kullanılıyor; `" "` ile kelimeler bölünüyordu ("try ing").
  - Site değişirse bozulacak yer burası. Örnek sayfalarla test etmek en kolayı.
- **Ağ kullanımı (kullanıcı için önemli, bozma):** Cambridge'e sadece **yeni** kelimede gidilir
  (EN + TR, 2 paralel istek). Sonucun tamamı SQLite'a JSON olarak yazılır. Listede gezinmek,
  kayıtlı kelimeyi tekrar Meta+S ile açmak ve göz butonu tamamen DB'den çalışır; kayıtlı kelimede
  sadece `lookups` artar. Ağa çıkan diğer tek yollar: sağ tık "Refresh from Cambridge" (`force`)
  ve bir ses dosyasının ilk çalınışı (sonra `~/.cache/foreign7/audio`'dan). Bulunamayan kelimeler
  kaydedilmez. Yeni bir özellik eklerken bu "bir kez çek, sonra yerelden oku" ilkesini koru.
- **DB (`db.py`):** SQLite `~/.local/share/foreign7/foreign7.db`, tablo `words(word UNIQUE,
  headword, levels, data JSON, lookups, created_at, updated_at)`. `data`, `cambridge.Result`'ın
  JSON hali (`Result.to_dict/from_dict`).
- **Ses:** mp3 `~/.cache/foreign7/audio`'ya indiriliyor, `ffplay`, `mpv` ya da `pw-play` ile
  çalınıyor (sırasıyla ilk bulunan).
- **API — veri modeli:** Sadece kullanıcının kendi verisi: `users`, `api_tokens`
  (sadece SHA-256 hash), `words(user_id, word, headword, levels text[], lookups, note,
  created_at, updated_at, deleted_at, version)`. Sözlük içeriği yok; JSON'da bilinmeyen alanlar
  reddediliyor (ör. `definition`).
- **API — senkronizasyon:** Global `word_version_seq` sırası. Her değişiklik yeni `version`
  alıyor. İstemci `since=cursor` ile çekiyor (`has_more` bitene kadar). Silme bir tombstone
  (`deleted_at`) bırakıyor; tekrar PUT kelimeyi geri getiriyor. Çakışma: `updated_at`'e göre
  son yazan kazanır (`ON CONFLICT ... WHERE words.updated_at <= excluded.updated_at`). Eski
  yazma 409 ve güncel kaydı döndürüyor. 5 dakikadan ileri `updated_at` reddediliyor. DELETE
  sunucu saatini kullanıyor.
  - Bilinen sınır: Eşzamanlı iki transaction'da sıra numarası commit sırasından farklı olabilir,
    teorik olarak bir istemci bir değişikliği kaçırabilir. Tek kullanıcılı kullanımda önemsiz;
    çok kullanıcıya açılırsa düşünülmeli.
- **API — kimlik doğrulama (JWT, kullanıcı isteği):** Kayıt uç noktası yok. Kullanıcı ve
  token'lar CLI ile oluşturuluyor; her cihaza ayrı token. Token, `golang-jwt/jwt/v5` ile HS256
  imzalı bir JWT: `iss=foreign7`, `aud=foreign7-api`, `sub`=user id, `jti`=`api_tokens.id`,
  `iat`; `exp` yok (cihaz token'ları süresiz).
  - Doğrulama iki adımlı: önce imza, algoritma (sadece HS256), iss, aud ve iat kontrolü (sahte
    token DB'ye gitmez). Sonra `api_tokens` satırı (`id=jti AND user_id=sub`) hâlâ var mı;
    `last_used_at` güncellenir. Satır kontrolü **bilerek** duruyor: revoke ve user delete anında
    etkili olsun diye. Saf stateless JWT'ye geçme.
  - `JWT_SECRET` değişirse tüm token'lar geçersiz olur. Anahtar rotasyonu (`kid`) yok.
  - Migration `0002_jwt_tokens.sql`: `token_hash` sütunu kaldırıldı, eski token'lar silindi.
  - `user delete` `--yes` olmadan sadece ne silineceğini gösterir; `--yes` ile kullanıcıyı,
    token'larını ve kelimelerini (CASCADE) siler.
- **API — migration:** `internal/database/migrations/*.sql` binary'ye gömülü. Sırayla,
  her biri kendi transaction'ında, advisory lock altında uygulanıyor; `schema_migrations`
  tablosu. sqlc da şemayı aynı klasörden okuyor. Yeni migration = yeni numaralı dosya; eski
  dosyalar değiştirilmez.
- **API — loglar:** JSON (slog). İstek logunda yol değil rota kalıbı (`r.Pattern`) yazılıyor,
  kelimeler loglara girmiyor.
- **API — imaj/CI:** Dockerfile `FROM --platform=$BUILDPLATFORM` ile çapraz derliyor
  (emülasyon yok). CI: `sqlc diff`, gofmt, vet, `go test -race` (postgres:19 servisi), ardından
  master'da `latest` + `sha-<commit>`, `api/vX.Y.Z` etiketinde `X.Y.Z` olarak
  `ghcr.io/ichbinbekir/foreign7-api`'ye gönderiyor. Test şemaları her testte rastgele adla
  açılıp siliniyor.
- **Wayland odak:** Görünür bir pencere kendini öne getiremiyor. `bring_to_front` pencereyi gizleyip
  yeniden gösteriyor.

## Dosya yapısı

```
foreign7/
├── CLAUDE.md            ← bu dosya (Türkçe)
├── LICENSE              ← MIT
├── .editorconfig  .gitignore
├── docs/
│   ├── README.md        ← proje özeti, ekran görüntüleri, Cambridge uyarısı (GitHub ana sayfası)
│   └── screenshot1.png  screenshot2.png  screenshot3.png
├── old/                 ← önceki sürüm (Go TUI), arşiv, geçmişi korunuyor
├── .github/workflows/api.yml   ← API testi + GHCR imajı
├── api/
│   ├── go.mod  sqlc.yaml  Makefile  Dockerfile  .dockerignore  README.md
│   ├── compose.yaml  .env.example  (.env: gitignore)  dev/initdb/01-test-database.sql
│   ├── cmd/foreign7-api/  main.go (serve, yönlendirme), admin.go (user/token komutları)
│   └── internal/
│       ├── database/  database.go (pool, migrate), migrations/*.sql, queries/*.sql
│       ├── store/     ← sqlc çıktısı, elle düzenleme
│       ├── server/    server.go, middleware.go, respond.go, words.go, server_test.go
│       └── auth/      token.go: JWT üretme/doğrulama (+ test)
└── desktop/
    ├── pyproject.toml   ← bağımlılıklar, `foreign7` gui-script
    ├── ruff.toml        ← indent-width = 2
    ├── install.sh  uninstall.sh
    ├── README.md
    └── src/foreign7/
        ├── app.py  cambridge.py  db.py  selection.py  shortcuts.py  __main__.py
        ├── data/foreign7.svg     ← uygulama ikonu
        └── ui/main_window.py  ui/word_view.py
```

## Komutlar

```sh
cd desktop
./install.sh --dev                     # venv + editable kurulum + masaüstü entegrasyonu
.venv/bin/foreign7                     # ya da ~/.local/bin/foreign7
.venv/bin/foreign7 --quit              # çalışan kopyayı durdur
.venv/bin/ruff format src && .venv/bin/ruff check src
./uninstall.sh [--purge]
```

API:

```sh
cd api
make test          # compose ile postgres açar, tüm testler (-race); önbelleksiz: go test -count=1
make run           # kaynaktan :8080 (.env'yi okur)
make up            # imajı derleyip postgres + api'yi compose ile başlat
make down          # durdur (veri kalır)
make generate      # SQL değişince (sqlc, podman imajıyla)
podman compose exec -T api /foreign7-api user add <ad> <cihaz>   # JWT üretir
podman compose exec -T api /foreign7-api user list
make clean         # container + volume + dev imajı + build artıkları
```

**GUI testi / ekran görüntüsü:** Gerçek Wayland platformunda, ekranda pencere açmadan çizdir.
Böylece native tema da görünür; offscreen platform Plasma temasını yüklemiyor:
`win.setAttribute(Qt.WA_DontShowOnScreen); win.show(); win.grab().save(...)`. Kullanıcının
DB'sini kirletmemek için `foreign7.db.Database.__init__` varsayılan yolunu geçici bir dosyaya
yönlendir. Ekran görüntüleri HiDPI (2200x1560).
**Kısayol testi:** `printf 'word' | wl-copy --primary`, ardından
`qdbus6 org.kde.kglobalaccel /component/foreign7 org.kde.kglobalaccel.Component.invokeShortcut lookup-selection`.
Test kelimesini sonra DB'den sil.

Sisteme yazılanlar: `~/.local/bin/foreign7` (symlink), `~/.local/share/applications/foreign7.desktop`,
`~/.local/share/icons/hicolor/scalable/apps/foreign7.svg`, `~/.config/autostart/foreign7.desktop`.
Çalışırken yazılanlar: `~/.local/share/foreign7/`, `~/.cache/foreign7/`, `~/.config/foreign7/`,
`kglobalshortcutsrc [foreign7]`.

## Yol haritası

Kullanıcının istekleri ve konuşulan fikirler. Öncelik sırası kullanıcıyla netleşecek.

**Desktop, yakın vade**
- [ ] Sistem tepsisi (tray): son eklenenler, tekrar sayısı rozeti. Ertelendi. Not: Wayland'de
      tray'e tıklayınca açılan panel Qt ile konumlanamıyor. Tray menüsü kullanılacak, zengin panel
      gerekirse ayrı bir plasmoid yazılacak.
- [ ] Cümle modu (Meta+D gibi bir kısayol; Plasma'da Meta+D dolu, başka tuş seçilmeli): cümleyi
      kaydetme ve **LLM ile yapısını basit İngilizceyle açıklama**. Kullanıcı LLM istiyor (Claude
      API). Ertelendi.
- [ ] Aralıklı tekrar (FSRS) ekranı: "unutma" sorununun asıl çözümü.
- [ ] KRunner eklentisi: video izlerken Meta+Space ile hızlıca kelime yazma.
- [ ] Kelimenin nerede görüldüğünü kaydetme (bağlam: cümle, kaynak). Browser eklentisiyle daha kolay.
- [ ] Kelimeye not ekleme, Anki'ye dışa aktarma.

**API / senkronizasyon**
- [x] `api/` v0.1: kelime listesi senkronizasyonu, token auth, CI + GHCR imajı.
- [x] CI'ın GitHub'daki ilk çalışması başarılı.
- [x] JWT token'lar (golang-jwt/jwt/v5), `user list`, `user delete`.
- [ ] İsteğe bağlı: token süresi (`exp`), `JWT_SECRET` rotasyonu (`kid`), rate limiting.
- [ ] Desktop'a senkronizasyon istemcisi: ayarlardan sunucu URL'si ve token; `lookups`,
      `updated_at` ve silmeler için yerel DB'ye alanlar (tombstone ya da değişiklik kuyruğu);
      pull (`since`) + push (PUT/DELETE). Tanımlar her cihazda yerelden ya da Cambridge'den gelir.
- [ ] VDS'e kurulum (podman + TLS için Caddy gibi bir reverse proxy). Kullanıcıyla planlanacak.
- [ ] FSRS tekrar verisi için API tablosu (tekrar ekranı yapılınca).

**Sonra**
- [ ] `mobile/`: Flutter uygulaması.
- [ ] Tarayıcı eklentisi: seçili kelimenin cümlesini ve sayfa adresini otomatik alma, YouTube
      altyazı satırı ve zaman damgası.

## Bilinen sorunlar / notlar

- Yeni bir şey seçmeden Meta+S'ye basılırsa son seçili metne bakılıyor (primary selection'ın doğası).
- Phrasal verb girişlerinde ("give up") IPA sadece "give" için geliyor (Cambridge böyle veriyor).

## Oturum günlüğü

- **2026-11-26 — Oturum 1:** Fikir ve mimari konuşuldu. İlk desktop sürümü yazıldı (Cambridge
  scraper, KGlobalAccel kısayolu, SQLite, kelime kartı, ana pencere). İlk sürüm pip PySide6 ile
  global `~/.venv`'de çalıştırıldı. Fusion görünümü yüzünden renkler `theme.py` ile kdeglobals'tan
  okunuyordu. Kullanıcı isteğiyle:
  - Yapı monorepo'ya çevrildi (`desktop/src/foreign7`).
  - Kod ve arayüz İngilizceye çevrildi, ruff ile 2 boşluk girinti ayarlandı.
  - Projeye özel venv kuruldu; `theme.py` silindi (sistem PySide6'ya geçiliyor).
  - `install.sh` ve `uninstall.sh` yazıldı.
  - Global `~/.venv`'e kurulan 11 paket kaldırıldı ve pip önbelleğindeki kalıntılar (88 MB)
    temizlendi.
  - git başlatıldı, ilk commit atıldı.

- **2026-11-26 — Oturum 1 (devam):**
  - Kullanıcı `pyside6`'yı kurdu. Kısmi güncelleme sorunu `pacman -Syu` ile çözüldü.
  - Native Breeze görünümü doğrulandı.
  - Kök README `docs/README.md`'ye taşındı; ekran görüntüleri eklendi.
  - MIT `LICENSE` eklendi, `pyproject.toml`'a `license = "MIT"` yazıldı.
  - Cambridge uyarısı README'lere, içerik kuralları bu dosyaya eklendi.
  - Kullanıcı repoyu GitHub'a koymayı planlıyor; e-postasının görünmesinde sorun yok.
  - Eski Go TUI projesi (`~/Documents/test/foreign7`, GitHub `ichbinbekir/foreign7` `master`)
    `git merge -s ours --allow-unrelated-histories` + `git read-tree --prefix=old/` ile `old/`
    altına alındı; 16 eski commit korundu. Yerel branch `main`'den `master`'a çevrildi ve normal
    push yapıldı.
  - Eski proje klasörü `~/Documents/test` silindi (içeriği `old/` altında ve GitHub'da).
  - Kullanıcı kararları: `old/` örnek alınmayacak (gerekirse kendisi söyleyecek). Commit serbest,
    push sadece kullanıcı isteyince.
  - Kullanıcı isteğiyle `uninstall.sh --purge` yine `~/.cache/foreign7`'nin tamamını siliyor.
    `old/` hiçbir şeyi etkilemez; betikler ve kod `old/` yokmuş gibi yazılır.
  - Kullanıcı doğruladı: pencerenin öne gelmesi ve telaffuz sesleri çalışıyor. Kullanıcının
    sorusu üzerine ağ kullanımı ilkesi "Teknik kararlar" bölümüne yazıldı.

- **2026-11-26 — Oturum 1 (API):** Kullanıcı isteği: Go, `net/http`, PostgreSQL (podman),
  sqlc, pgx; GitHub Actions ile otomatik imaj, adı `Dockerfile`. `api/` yazıldı. Testler, podman
  ile imaj derleme (amd64 + arm64), container içinde uçtan uca test ve actionlint yapıldı.
  sqlc podman imajıyla çalıştırılıyor (go.mod'a araç bağımlılığı eklenmedi). Yerel test
  kaynakları `make clean` ile silindi. Kullanıcı isteğiyle push edildi (`37ef347`).

- **2026-11-26 — Oturum 1 (API, devam):** Push edildi; CI başarılı, imaj GHCR'da. Kullanıcı
  isteğiyle token'lar `golang-jwt/jwt/v5` ile JWT'ye çevrildi (revoke için DB satırı kontrolü
  korunarak), `user list` ve `user delete [--yes]` eklendi, migration 0002. Testler (JWT
  reddetme durumları, revoke, user delete cascade) ve container içinde uçtan uca deneme yapıldı.
  Commit edildi, push edilmedi.
- **2026-11-26 — Oturum 1 (API, compose):** Kullanıcı isteğiyle godotenv ile `.env` desteği,
  `compose.yaml` (Makefile'daki podman komutlarının yerine) ve sadeleşmiş Makefile. Kullanıcı
  `podman-compose` kurdu. `make test` / `make up` / kullanıcı + JWT + curl / `make clean`
  uçtan uca doğrulandı. Push edildi (`3715bfc`), CI başarılı.
