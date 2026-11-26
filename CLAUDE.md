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
3. **Makine temiz kalmalı:**
   - Kullanıcının global Python'u `~/.venv` (fish'te varsayılan). **Buraya proje paketi kurma.**
     Her şey projeye özel venv'e (`desktop/.venv`) gider.
   - Sisteme yazılan her dosya `desktop/install.sh`'in başında listelenmeli ve
     `desktop/uninstall.sh` onu silmeli. Yeni bir dosya ya da konum eklersen iki betiği de güncelle.
   - pip önbellek kullanmasın (`PIP_NO_CACHE_DIR=1`, install.sh böyle yapıyor).
   - Sistem paketi (pacman) gerekirse kullanıcıya sor; sudo'yu kullanıcı çalıştırıyor. Kaldırma
     komutunu da söyle (`sudo pacman -Rns <paket>`).
4. **Tema:** Elle renk, stil ya da font yazılmaz. Uygulama sistem Qt'si (pacman `pyside6`) ile
   çalışır, Plasma'nın platform temasını (Breeze, renkler, ikonlar) kendiliğinden alır. Renkler
   `palette(...)` ya da `QPalette` rollerinden gelir. Uygulamaya özel tek renkler CEFR seviye
   rozetleri (`ui/word_view.py: LEVEL_COLORS`).
5. **Git:** Kullanıcı isteyince commit at. Commit mesajları İngilizce, sonunda attribution satırı.
6. **Monorepo:** Kökte `desktop/` var. İleride `api/` (Go, VDS'te) ve `mobile/` (Flutter) gelecek.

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

### Yarım kalan / doğrulanmamış
- [ ] **Kullanıcının `sudo pacman -S pyside6` çalıştırması bekleniyor.** Ardından
      `desktop/install.sh --dev` çalıştırılacak. venv (`desktop/.venv`) ve ruff zaten kurulu,
      PySide6 olmadığı için uygulama şu an açılmıyor. install.sh PySide6 yoksa durup komutu yazıyor.
- [ ] Sistem Qt ile **native Breeze görünümü doğrulanmadı.** Kurulumdan sonra offscreen ekran
      görüntüsüyle ve kullanıcıya sorarak kontrol et. Eski `theme.py` hack'i silindi.
- [ ] Fiziksel Meta+S basımı test edilmedi. DBus `invokeShortcut` ile aynı sinyal yolu test edildi
      ve çalıştı.
- [ ] Wayland'de pencere arkadayken öne gelme (`MainWindow.bring_to_front`, hide+show hilesi) test
      edilmedi.
- [ ] Telaffuz sesinin gerçekten çaldığı test edilmedi.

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
- **DB (`db.py`):** SQLite `~/.local/share/foreign7/foreign7.db`, tablo `words(word UNIQUE,
  headword, levels, data JSON, lookups, created_at, updated_at)`. `data`, `cambridge.Result`'ın
  JSON hali (`Result.to_dict/from_dict`).
- **Ses:** mp3 `~/.cache/foreign7/audio`'ya indiriliyor, `ffplay`, `mpv` ya da `pw-play` ile
  çalınıyor (sırasıyla ilk bulunan).
- **Wayland odak:** Görünür bir pencere kendini öne getiremiyor. `bring_to_front` pencereyi gizleyip
  yeniden gösteriyor.

## Dosya yapısı

```
foreign7/
├── CLAUDE.md            ← bu dosya (Türkçe)
├── README.md            ← monorepo özeti (İngilizce)
├── .editorconfig  .gitignore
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
QT_QPA_PLATFORM=offscreen ...          # ekran görüntüsüyle GUI testi (widget.grab().save())
./uninstall.sh [--purge]
```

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

**Sonra**
- [ ] `api/`: Go ile VDS'te çalışan senkronizasyon API'si.
- [ ] `mobile/`: Flutter uygulaması.
- [ ] Tarayıcı eklentisi: seçili kelimenin cümlesini ve sayfa adresini otomatik alma, YouTube
      altyazı satırı ve zaman damgası.

## Bilinen sorunlar / notlar

- Yeni bir şey seçmeden Meta+S'ye basılırsa son seçili metne bakılıyor (primary selection'ın doğası).
- Phrasal verb girişlerinde ("give up") IPA sadece "give" için geliyor (Cambridge böyle veriyor).
- `~/.local/share/foreign7/foreign7.db` içinde test kaydı "overwhelmed" var.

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

  Bekleyen: kullanıcı `sudo pacman -S pyside6` çalıştıracak, sonra `install.sh --dev` ve native
  görünüm kontrolü yapılacak.
