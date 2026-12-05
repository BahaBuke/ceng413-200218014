# Product

> Team-owned product intent. Written in the vibe-coder's language.
> Agents: record business rules the vibe-coder states in chat here (their words), and
> update the matching `docs/FEATURES.md` row in the same change-set.

## What this is

**TraceBoard**: gereksinimleri, sprintleri ve testleri tek yerde takip eden bir web uygulaması
(CENG413 dönem projesi). Yönetici proje ve epic'leri açar, iş analisti fonksiyonel
gereksinimleri ve kabul kriterlerini yazar, QA analisti gereksinimlere bağlı test senaryolarını
yazıp çalıştırır. Test sonucu girildiği anda gereksinimin ve sprintin durumu güncellenir.

İzlenebilirlik: epic → gereksinim → test senaryosu → adım → sonuç.

## Who it is for

- Yönetici / PM: proje, epic (öncelikli), sprint ve sprint kapsamı
- İş analisti: fonksiyonel gereksinimler ve kabul kriterleri
- QA analisti: test senaryoları, adımlar, test çalıştırma ve sonuç (gerekirse kanıt linki)

## Rules (agreed with the vibe-coder)

- **Durum kuralları (hocanın tablosu):** Bir adım başarısızsa test başarısız; bütün adımlar geçtiyse test geçti. Bir gereksinimin bütün testleri geçtiyse "verified", herhangi biri başarısızsa "failed", henüz çalışmamış test varsa (ya da hiç test yoksa) "waiting for tests".
- **En son çalıştırma geçerli:** Bir testin durumu, o testin en son çalıştırmasından hesaplanır.
- **Canlı durum:** QA bir sonuç girdiğinde gereksinim ve sprint panosu hemen değişir; pano 5 saniyede bir kendini yeniler.
- **Geçmiş:** Her çalıştırma, adımların o anki halini saklar; sonradan adım değişse de geçmiş bozulmaz.
- **Arşiv:** Arşivlenen proje listeden gizlenir ve salt okunur olur; geri açılabilir.
- **Kapalı sprint:** Kapalı sprintin kapsamı değişmez; sprint tekrar açılabilir.
- **Arayüz dili:** İngilizce.
- **Teknik:** Uygulama durumsuz, veriler VibeHub'daki PostgreSQL'de. `DATABASE_URL` yoksa bellek içi demo modunda çalışır (veri kaybolur).
- **Onay:** Commit, push, build ve deploy her seferinde vibe-coder'ın onayıyla yapılır.

## Out of scope (for now)

- Giriş ve proje bazlı roller (isteğe bağlı özellik, zorunlu kısım bitince)
- Dosya olarak kanıt yükleme (şimdilik kanıt bir link)
- AI özellikleri (isteğe bağlı; kendi API anahtarıyla)
