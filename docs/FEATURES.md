# Features

> Thin capability index for agents — **one line per capability**.
> New or changed capability → add/update one row in the same change-set as the code.
> `ssot` = the code path that is the source of truth (not a doc essay).
> Summaries may use the product language; ids, headers and status values stay English.

The FR numbering follows the five blocks of the term project briefing. The official FR text was
not available when this was written; check it against the course list and adjust the rows.

| id | status | summary | path | depends_on | conflicts_with | ssot |
|----|--------|---------|------|------------|----------------|------|
| FR-01 | shipped | Proje oluşturma | `POST /projects` | — | — | `internal/web/handlers.go` |
| FR-02 | shipped | Proje düzenleme | `POST /projects/{id}` | FR-01 | — | `internal/web/handlers.go` |
| FR-03 | shipped | Proje arşivleme / geri açma; arşiv salt okunur | `POST /projects/{id}/archive` | FR-01 | — | `internal/web/handlers.go` `writableProject` |
| FR-04 | shipped | Epic oluşturma/düzenleme, öncelik (Low–Critical), önceliğe göre sıralı | `/projects/{id}#epics`, `/epics/{id}` | FR-01 | — | `internal/trace/model.go` `Priority` |
| FR-05 | shipped | Epic altında gereksinim + kabul kriterleri | `POST /projects/{id}/requirements` | FR-04 | — | `internal/web/handlers.go` |
| FR-06 | shipped | Gereksinim düzenleme (epic değiştirme dahil) | `POST /requirements/{id}` | FR-05 | — | `internal/web/handlers.go` |
| FR-07 | shipped | Gereksinim filtreleme: epic, sprint, durum, metin | `GET /projects/{id}/requirements` | FR-05 | — | `internal/web/views.go` `Filter` |
| FR-08 | shipped | Gereksinime bağlı testleri ve son sonuçlarını görme | `GET /requirements/{id}` | FR-09 | — | `internal/web/views.go` `TestsFor` |
| FR-09 | shipped | Test senaryosu oluşturma, gereksinimlere bağlama | `POST /projects/{id}/tests` | FR-05 | — | `internal/store/store.go` |
| FR-10 | shipped | Sıralı test adımları: ekle, düzenle, yukarı/aşağı taşı, sil | `/tests/{id}#steps`, `/steps/{id}` | FR-09 | — | `internal/store/*/` `MoveStep`, `DeleteStep` |
| FR-11 | shipped | Test senaryosu düzenleme | `POST /tests/{id}` | FR-09 | — | `internal/web/handlers.go` |
| FR-12 | shipped | Test–gereksinim bağlantılarını değiştirme | `POST /tests/{id}/links` | FR-09 | — | `SetTestCaseLinks` |
| FR-13 | shipped | Test senaryosu kopyalama (adımlar + bağlantılar, geçmiş hariç) | `POST /tests/{id}/copy` | FR-10 | — | `CopyTestCase` |
| FR-14 | shipped | Sprint oluşturma/düzenleme (ad, hedef, tarihler) | `/projects/{id}/sprints`, `/sprints/{id}` | FR-01 | — | `internal/web/handlers.go` `readSprint` |
| FR-15 | shipped | Sprinte gereksinim ekleme (başka sprintten taşıma dahil) | `POST /sprints/{id}/requirements` | FR-14 | — | `changeScope` |
| FR-16 | shipped | Sprintten gereksinim çıkarma | `POST /sprints/{id}/requirements/{rid}/remove` | FR-15 | — | `changeScope` |
| FR-17 | shipped | Sprint durumları: planned → active → closed (yeniden açma); kapalı sprintin kapsamı donuk | `POST /sprints/{id}/state` | FR-14 | — | `internal/trace/model.go` `CanMoveTo` |
| FR-18 | shipped | Test çalıştırma başlatma (sprint ve çalıştıran kişi ile); adımların anlık kopyası | `POST /tests/{id}/runs` | FR-10 | — | `StartRun` |
| FR-19 | shipped | Adım sonucu: passed / failed / not run, gerçek sonuç, kanıt linki | `POST /runs/{id}/steps/{pos}` | FR-18 | — | `SetStepOutcome` |
| FR-20 | shipped | Türetilen test sonucu (adım başarısız → test başarısız; hepsi geçti → geçti) | everywhere | FR-19 | — | `internal/trace/status.go` `RunStatus` |
| FR-21 | shipped | Türetilen gereksinim durumu: verified / failed / waiting for tests | everywhere | FR-20 | — | `internal/trace/status.go` `RequirementStatusOf` |
| FR-22 | shipped | Canlı durum: sonuç girilince gereksinim ve sprint ilerlemesi hemen değişir | `/requirements/{id}`, `/sprints/{id}` | FR-21 | — | `internal/trace/status.go` `Evaluate` |
| FR-23 | shipped | Sprint panosu (3 sütun), 5 sn'de bir kendini yeniler | `GET /sprints/{id}` | FR-22 | — | `internal/web/templates/sprint.html`, `static/js/live.js` |
| FR-24 | shipped | Geçmiş: proje bazında tüm çalıştırmalar, en yeni önce, sayfa başına 50; test ve sprint sayfasında son 50 | `/projects/{id}/history?page=N`, `/tests/{id}` | FR-18 | — | `ListRuns(RunQuery)` |
| probes | shipped | `/healthz` her zaman 200; `/readyz` veritabanına ping atar | `/healthz`, `/readyz` | — | — | `internal/web/server.go` |
| pipeline | shipped | Kalite kapısı: lint, test (≥%80, Postgres dahil), sast, secrets, deps, docker | `pipeline.sh`, `.github/workflows/ci.yml` | — | — | `pipeline.sh` |

## Status values

`planned` · `wip` · `shipped` · `deprecated`
