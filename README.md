# 🔗 url-shortener

Yerel olarak çalışan, bellek içi (in-memory) basit bir URL kısaltma
servisi. Geliştirme/test ortamlarında, demo hazırlarken, veya küçük
dahili ekipler için kendi URL kısaltıcınızı çalıştırmak için.

## Özellikler

- ⚡ Basit REST API: kısaltma, yönlendirme, istatistik
- 🔒 Kriptografik olarak güvenli rastgele kod üretimi (`crypto/rand`)
- 📊 Her kısa link için tıklama sayacı
- 🧵 Thread-safe (eşzamanlı istekler güvenle işlenir, `sync.RWMutex` ile)
- 🪶 Sıfır harici bağımlılık — sadece Go standart kütüphanesi
- 💾 Bellek içi depolama (basit/hızlı, ama sunucu yeniden başlatıldığında veriler kaybolur)

## Kurulum

```bash
go build -o url-shortener .
```

## Kullanım

```bash
# Sunucuyu başlat (varsayılan port 8080)
./url-shortener

# Farklı port
./url-shortener --port 3000
```

### Kısa link oluşturma

```bash
curl -X POST http://localhost:8080/api/shorten \
  -d '{"url":"https://example.com/cok/uzun/bir/yol"}'
```

Yanıt:
```json
{
  "short_code": "aB3xY9",
  "short_url": "http://localhost:8080/aB3xY9",
  "original_url": "https://example.com/cok/uzun/bir/yol"
}
```

### Kısa linke gitme (yönlendirme)

```bash
curl -i http://localhost:8080/aB3xY9
# HTTP/1.1 302 Found
# Location: https://example.com/cok/uzun/bir/yol
```

Tarayıcıda bu linki açtığınızda otomatik olarak orijinal URL'e
yönlendirilirsiniz.

### İstatistikleri görme

```bash
curl http://localhost:8080/api/stats/aB3xY9
```

```json
{
  "original_url": "https://example.com/cok/uzun/bir/yol",
  "short_code": "aB3xY9",
  "created_at": "2024-01-15T10:30:00Z",
  "clicks": 5
}
```

### Tüm linkleri listeleme

```bash
curl http://localhost:8080/api/list
```

| Endpoint | Method | Açıklama |
|---|---|---|
| `/api/shorten` | POST | Yeni kısa link oluştur (body: `{"url": "..."}`) |
| `/api/stats/<kod>` | GET | Bir linkin istatistiklerini gör |
| `/api/list` | GET | Tüm linkleri listele |
| `/<kod>` | GET | Orijinal URL'e yönlendir (ve tıklama sayacını artır) |

## Sınırlamalar

- **Veri kalıcı değildir** — sunucu yeniden başlatıldığında tüm
  kısaltılmış linkler kaybolur. Kalıcı depolama gerekiyorsa SQLite
  veya başka bir veritabanı entegrasyonu eklenmelidir.
- Bu araç **yerel/geliştirme kullanımı** için tasarlanmıştır; genel
  internete açık bir üretim ortamı için rate limiting, kimlik
  doğrulama ve kalıcı depolama gibi ek katmanlar gerekir.

## Lisans

MIT


---

> Made in [discord.gg/codeshare](https://discord.gg/codeshare) · [astra-dev.com.tr](https://astra-dev.com.tr)
