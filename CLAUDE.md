# CLAUDE.md

Bu dosya, bu repoda çalışan Claude Code (ve diğer ajanlar) için rehberdir.

## Proje: Çengelo

**Çengelo**, klasik **çengel bulmacayı** canlı bir **1v1 düelloya** dönüştüren web oyunudur.
İki oyuncu **aynı tahtada, aynı anda** bulmacayı çözer; bir kelimeyi önce doğru dolduran
oyuncu o kelimenin karelerini **kapar** ve kareler rakibe **kapanır**. Oyun bilgi kadar
**hız ve bölge kontrolü** üzerine kuruludur.

- **Domain:** `cengelo.com`
- **Tek satır:** Canlı, iki kişilik çengel bulmaca düellosu — aynı tahtada bölge kapışması.

## Temel Mekanik

- **Mod:** Aynı tahtada çekişme (territory / bölge kapma).
- **Zamanlama:** Canlı / eş zamanlı — iki oyuncu da aynı anda tahtada.
- **Kapma:** Bir kelimeyi önce doğru dolduran, o kelimenin tüm karelerini kapar.
- **Kapanma:** Kapılan kareler rakibe kilitlenir; rakip o karelere giremez/değiştiremez.
- **Bitiş:** Bulmaca biter veya süre dolar.
- **Kazanan:** Bölge kontrolüne göre belirlenir (puanlama detayı aşağıda — henüz açık).

## Oynanış Akışı

1. İki oyuncu eşleşir, ortak bir çengel bulmaca yüklenir.
2. Süre başlar; ikisi de aynı anda kelimeleri çözmeye çalışır.
3. Doğru çözülen kelimenin kareleri, çözen oyuncunun rengine boyanır ve kilitlenir.
4. Bulmaca biter ya da süre dolar; bölge kontrolüne göre kazanan belirlenir.

## Açık / Karara Bağlanacak Tasarım Soruları

Bunlar henüz **netleşmedi** — kod yazmadan önce ilgili karar netleştirilmeli:

- **Puanlama:** Kare sayısı mı, kelime sayısı mı, bonus kareler mi? (Seçenekler değerlendiriliyor.)
- **Çakışan kareler:** İki kelimenin paylaştığı bir kare (kesişim) kime ait olur? Önce
  hangi kelimeyi tamamlayana mı, yoksa kareyi son dokunana mı?
- **Kısmi doğru / yanlış giriş:** Yanlış harf girişinde ceza/feedback var mı?
- **Süre modeli:** Sabit süre mi, kalan kare azaldıkça hızlanan mı?
- **Eşleşme:** Rastgele eşleşme, davet linki, oda kodu?
- **Bulmaca kaynağı:** Hazır bulmaca havuzu mu, üretici mi, lisanslı içerik mi?

## Teknoloji Yığını

Karar verildi (MVP / hobi, web-first, ileride mobil):

| Katman | Seçim |
|---|---|
| Backend | **Go** — otoritatif oyun sunucusu, oda durumu **in-memory** |
| Realtime | **WebSocket** — delta mesajlar (her tuşta tüm tahta değil) |
| Frontend | **TypeScript + React** (web; mobil sonra aynı API'yi kullanır) |
| DB | **PostgreSQL** — corpus (kelime/ipucu) + puzzle bank + hesap/maç geçmişi |
| Cache/queue | (sonra) Redis — eşleşme kuyruğu / pub-sub. MVP'de gereksiz. |

Gerçek zamanlı, eş zamanlı çok oyunculu bir oyun olduğu için tasarım ilkeleri:

- **Otoritatif sunucu:** Kelime tamamlama ve kare kapma kararı **Go sunucusunda** verilir;
  istemciye güvenilmez (hile / yarış koşulu önlemi).
- **Düşük gecikme:** Kalıcı WebSocket + sadece **değişen kareler (delta)** + istemcide
  **optimistic UI** + sunucuyu oyunculara yakın tek bölgede (TR/Frankfurt) tutmak.
- **Çakışma çözümü:** Aynı kareyi/kelimeyi aynı anda kapma için sunucuda deterministik
  sıralama (sunucuya ilk ulaşan kazanır).
- **Maç durumu:** Go sunucusunda **in-memory**; yalnızca maç bitince geçmiş Postgres'e yazılır.

## İçerik (Bulmaca Corpus) Pipeline

Çengel bulmacada **soru = sözlük tanımı, cevap = kelime**. Corpus, profesyonel
"bulmaca sözlüğü" mantığıyla kurulur (puanlı kelime listesi + soru→cevap arşivi).

- **Kaynak:** `bulmaca-sozlugum.com` (BFS crawl ile gezilir; site indeks/sitemap sunmaz).
  - Not: `bulmacacozumleri.com` içerik sayfalarını cloak'lar (ana sayfa hariç tüm
    sayfalara 404 döner, UA fark etmez) — scrape'e kapalı, kullanılmıyor.
- **Şema:**
  - `word(answer UNIQUE, length, score)` — kesişim için `(length, score)` indeksli.
  - `clue(word_id, text, source, weight)` — bir kelimenin N ipucu; `weight` =
    kaynaktaki güvenilirlik sayısı (nbdf). **Gürültü filtresi:** `weight>=1` (veya 3).
- **Önemli kalite notu:** Kaynak çoktan-çoğa ve gürültülü — genel sorular (ör. "Gizli
  bilgi") onlarca aday cevap döndürür; çoğu `weight=0` (doğrulanmamış). Puzzle üretiminde
  yalnızca yeterli `weight`'li soru→cevap çiftleri kullanılmalı.
- **Akış:** crawl → `clues.jsonl` → normalize/dedup → Postgres upsert → puanla → (offline)
  puzzle bank üret. Maç başında hazır bulmaca seçilir; üretim gecikmesi PvP'ye yansımaz.
- **Telif:** Kaynak metinleri 3. tarafa ait — MVP/hobi'de düşük risk; ticarileşmeden önce
  ipuçlarını kendi üret/aç-lisanslı (TDK tanımı / Wiktionary CC) kaynağa geç.

> Yerel geliştirme: `docker run` ile Postgres 15432 portunda; scraper Python (stdlib),
> DB yükleme `psql COPY + upsert` (`load.sh`). Bunlar henüz repoya taşınmadı (scratchpad'de
> doğrulandı) — monorepo iskeleti kurulunca `tools/scraper/` altına alınacak.

## Repo Durumu

- Ana dal: `main`
- Şu an yalnızca iskelet (`README.md`). Henüz uygulama kodu yok.

## Ajanlar İçin Notlar

- Proje dokümantasyonu ve iletişim dili **Türkçe**.
- Yeni bir özellik/akış kurmadan önce yukarıdaki **Açık Tasarım Soruları**ndan ilgili olanı
  netleştir; varsayımla ilerleme.
- Teknoloji yığını seçildiğinde bu dosyaya **build / test / çalıştırma** komutlarını ekle.
