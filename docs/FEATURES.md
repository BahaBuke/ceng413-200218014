# Features

> Thin capability index for agents — **one line per capability**.
> New or changed capability → add/update one row in the same change-set as the code.
> `ssot` = the code path that is the source of truth (not a doc essay).
> Summaries may use the product language; ids, headers and status values stay English.

| id | status | summary | path | depends_on | conflicts_with | ssot |
|----|--------|---------|------|------------|----------------|------|
| probes | shipped | `/healthz`, `/readyz` her zaman 200, auth'tan önce | `server.go` | — | — | `server.go` `newServer` |
| landing | shipped | Ana sayfa: hero (PCB SVG), sahte canlı konsol, bölüm tanıtımı | `/` | i18n, theme | — | `web/templates/home.html`, `web/static/js/console.js` |
| i18n | shipped | Varsayılan Türkçe, `?lang=en` / `lang` çerezi ile İngilizce | all pages | — | — | `i18n.go` |
| theme | shipped | Lacivert/kızıl tema, özgün mühür, siyah şerit, ≤1200px ikincil menü gizli, kendi fontlarımız | all pages | — | CDN fonts | `web/static/css/site.css`, `web/templates/layout.html` |
| chat | shipped | AI sohbeti `VK_LLM_*` ile; yoksa "AI not configured"; IP başına 10/dk | `/chat` | AI gateway | — | `chat.go` |
| mail | shipped | İletişim formu `VK_MAIL_*` + `CONTACT_TO` ile; yoksa devre dışı; 3/10dk | `/mail` | mail gateway | — | `mail.go` |
| control-panel | shipped | Bağlı bileşenler (env var varlığı), değerler asla gösterilmez | `/app` | — | — | `components.go` |
| sso | shipped | `VK_AUTH_URL`+`VK_AUTH_PATH` varsa platform giriş proxy'si, imzalı çerez oturumu; yoksa atlanır | `/login`, `/logout`, `/app` | login proxy | in-app OAuth | `auth.go` |
| shutdown | shipped | SIGTERM'de 20 sn düzgün kapanış | process | — | — | `main.go` |
| pipeline | shipped | Yerel ve CI kalite kapısı: lint, test (≥%80), sast, secrets, deps, docker | `pipeline.sh`, `.github/workflows/ci.yml` | — | — | `pipeline.sh` |

## Status values

`planned` · `wip` · `shipped` · `deprecated`
