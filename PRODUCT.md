# Product

> Team-owned product intent. Written in the vibe-coder's language.
> Agents: record business rules the vibe-coder states in chat here (their words), and
> update the matching `docs/FEATURES.md` row in the same change-set.

## What this is

Okan Üniversitesi Bilgisayar Mühendisliği için **resmî olmayan** bir öğrenci vitrin sitesi
(CENG413 dönem projesi). Görünüm teması "Faculty PCB showcase": lacivert ve kızıl renkler,
baskı devre (PCB) görseli ve sahte bir canlı konsol. Site, dönem boyunca öğrenilenleri
(Docker, Kubernetes, CI/CD) VibeHub üzerinde çalışan bir uygulama olarak gösterir.

## Who it is for

- CENG413 dersinin hocası ve asistanları (değerlendirme)
- Bölüm öğrencileri ve siteyi ziyaret eden herkes

## Rules (agreed with the vibe-coder)

- **Dil:** Varsayılan Türkçe; İngilizce isteğe bağlı (`?lang=en` veya `lang` çerezi).
- **Resmî değil:** Altbilgide her zaman "Unofficial student demo. Not affiliated with Okan University." yazar. Üniversitenin resmî logosu kullanılmaz; başlıktaki mühür özgün bir SVG'dir (daire içinde üç sütun).
- **Görünüm:** Lacivert başlık, altında siyah fakülte şeridi; 1200px ve altında ikincil menü gizlenir. Kahraman alanında özgün PCB görseli, ana sayfada kayan satırlı sahte konsol.
- **Fontlar:** Red Hat Display ve Red Hat Text sitenin kendisinden sunulur; CDN yok.
- **Sohbet (`/chat`):** `VK_LLM_*` varsa çalışır; yoksa "AI not configured" gösterir, uygulama çökmez.
- **İletişim (`/mail`):** `VK_MAIL_*` ve alıcı (`CONTACT_TO`) varsa çalışır; yoksa form devre dışı görünür.
- **Kontrol paneli (`/app`):** `DATABASE_URL`, `REDIS_URL`, `RUSTFS_*` değişkenlerinin yalnızca var olup olmadığını gösterir; değerleri asla göstermez.
- **Giriş (`/login`, `/logout`):** Yalnızca `VK_AUTH_URL` ve `VK_AUTH_PATH` ayarlıysa SSO; yoksa giriş atlanır, böylece ilk deploy çalışır.
- **Platform:** `/healthz` ve `/readyz` 200 döner ve auth'tan önce kaydedilir. Tüm ayarlar ortam değişkeninden gelir, kaynakta veya Dockerfile'da sır yok. Durumsuz (stateless); SIGTERM'de 20 saniyelik düzgün kapanış.
- **Onay:** Commit, push, build ve deploy her seferinde vibe-coder'ın onayıyla yapılır.

## Out of scope (for now)

- Kullanıcı kaydı, veritabanında veri saklama, dosya yükleme
- Üniversite hakkında resmî bilgi (kadro, tarih, ücret, kayıt) vermek
