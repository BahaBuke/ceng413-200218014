package main

import (
	"net/http"
	"time"
)

// Turkish is the default language; English is optional via ?lang=en or the
// "lang" cookie that the query parameter sets.
const (
	langTR     = "tr"
	langEN     = "en"
	langCookie = "lang"
)

// pickLang decides the page language and, when ?lang= is given, remembers it.
func pickLang(w http.ResponseWriter, r *http.Request) string {
	if q := r.URL.Query().Get("lang"); q == langTR || q == langEN {
		http.SetCookie(w, &http.Cookie{
			Name:     langCookie,
			Value:    q,
			Path:     "/",
			MaxAge:   int((365 * 24 * time.Hour).Seconds()),
			HttpOnly: true,
			Secure:   true, // browsers also accept Secure cookies on http://localhost
			SameSite: http.SameSiteLaxMode,
		})
		return q
	}
	if c, err := r.Cookie(langCookie); err == nil && (c.Value == langTR || c.Value == langEN) {
		return c.Value
	}
	return langTR
}

// translate returns the text for key in lang, falling back to Turkish, then to the key.
func translate(lang, key string) string {
	if m, ok := messages[lang]; ok {
		if s, ok := m[key]; ok {
			return s
		}
	}
	if s, ok := messages[langTR][key]; ok {
		return s
	}
	return key
}

var messages = map[string]map[string]string{
	langTR: {
		"site.title":       "Okan Üniversitesi · Bilgisayar Mühendisliği",
		"site.subtitle":    "Öğrenci vitrini · resmî değil",
		"nav.home":         "Ana sayfa",
		"nav.chat":         "Yapay zekâ sohbeti",
		"nav.mail":         "İletişim",
		"nav.app":          "Kontrol paneli",
		"nav.login":        "Giriş",
		"nav.logout":       "Çıkış",
		"nav.lang":         "Dil",
		"strip.text":       "Faculty PCB showcase · Bilgisayar Mühendisliği öğrenci projeleri · CENG413 · 2026 Güz",
		"hero.kicker":      "Devreden buluta",
		"hero.title":       "Bir öğrencinin dönem boyunca kurduğu yazılım teslim hattı",
		"hero.lead":        "Bu site, CENG413 dersinde öğrenilenlerin çalışan bir örneği: Docker imajı, Kubernetes probe'ları, ortam değişkenleriyle yapılandırma ve kalite kapılı bir CI/CD hattı.",
		"hero.cta.chat":    "Sohbeti dene",
		"hero.cta.app":     "Kontrol paneli",
		"hero.img.alt":     "Lacivert bir baskı devre kartı üzerinde kızıl yollar ve bir mikroçip çizimi",
		"console.title":    "canlı konsol",
		"console.badge":    "simülasyon",
		"console.note":     "Bu panel gerçek sistem verisi göstermez; satırlar tarayıcıda üretilen örnek durum mesajlarıdır.",
		"intro.title":      "Bölüm ve ders hakkında",
		"intro.lead":       "Bilgisayar Mühendisliği bölümü için, CENG413 dersini alan bir Yazılım Mühendisliği öğrencisinin hazırladığı resmî olmayan bir proje vitrini. İçerik, dersin dönem boyunca yapılan çalışmalarına dayanır.",
		"intro.c1.title":   "Konteyner",
		"intro.c1.text":    "Çok aşamalı Dockerfile, sabitlenmiş sürümler, root olmayan kullanıcı ve sağlık kontrolü.",
		"intro.c2.title":   "Kubernetes",
		"intro.c2.text":    "Readiness ve liveness probe'ları, kaynak sınırları, ConfigMap ve Secret ile yapılandırma.",
		"intro.c3.title":   "CI/CD ve DevSecOps",
		"intro.c3.text":    "Lint, test, SAST, sır ve bağımlılık taramaları: kırmızı kapı varsa yayın yok.",
		"chat.title":       "Yapay zekâ sohbeti",
		"chat.lead":        "Sorular platformun yapay zekâ geçidi üzerinden yanıtlanır. Yanıtlar hatalı olabilir; resmî bilgi değildir.",
		"chat.disabled":    "Yapay zekâ yapılandırılmadı (AI not configured). Platformda AI Gateway açılınca bu sayfa çalışır.",
		"chat.model":       "Model",
		"chat.placeholder": "Bir soru yazın…",
		"chat.send":        "Gönder",
		"chat.thinking":    "Yanıt bekleniyor…",
		"chat.error":       "Yanıt alınamadı. Lütfen biraz sonra tekrar deneyin.",
		"chat.nojs":        "Sohbet için JavaScript gerekir.",
		"mail.title":       "İletişim",
		"mail.lead":        "Proje hakkında bir mesaj bırakın.",
		"mail.disabled":    "İletişim formu devre dışı: platformda posta geçidi (Mail) ayarlı değil.",
		"mail.norecipient": "İletişim formu devre dışı: alıcı adresi (CONTACT_TO) ayarlı değil.",
		"mail.name":        "Adınız",
		"mail.email":       "E-posta adresiniz",
		"mail.message":     "Mesajınız",
		"mail.send":        "Gönder",
		"mail.sent":        "Teşekkürler, mesajınız iletildi.",
		"mail.invalid":     "Lütfen adınızı, geçerli bir e-posta adresini ve en az 10 karakterlik bir mesaj girin.",
		"mail.failed":      "Mesaj şu anda gönderilemedi. Lütfen daha sonra tekrar deneyin.",
		"mail.ratelimit":   "Çok fazla deneme yapıldı. Lütfen birkaç dakika sonra tekrar deneyin.",
		"app.title":        "Kontrol paneli",
		"app.lead":         "Bu servise bağlı bileşenler. Yalnızca bir ayarın tanımlı olup olmadığı gösterilir; değerler asla gösterilmez.",
		"app.signedin":     "Oturum açan kullanıcı",
		"app.component":    "Bileşen",
		"app.keys":         "Ortam değişkenleri",
		"app.status":       "Durum",
		"app.linked":       "bağlı",
		"app.notlinked":    "bağlı değil",
		"app.partial":      "eksik ayar",
		"app.postgres":     "PostgreSQL veritabanı",
		"app.redis":        "Redis önbellek",
		"app.rustfs":       "RustFS nesne depolama",
		"app.ai":           "AI Gateway",
		"app.mail":         "Posta geçidi",
		"app.sso":          "Giriş (SSO)",
		"footer.note":      "Resmî olmayan öğrenci demosu. Okan Üniversitesi ile bağlantılı değildir.",
		"footer.course":    "CENG413 dönem projesi",
		"notfound.title":   "Sayfa bulunamadı",
		"notfound.text":    "Aradığınız sayfa yok. Ana sayfaya dönebilirsiniz.",
	},
	langEN: {
		"site.title":       "Okan University · Computer Engineering",
		"site.subtitle":    "Student showcase · unofficial",
		"nav.home":         "Home",
		"nav.chat":         "AI chat",
		"nav.mail":         "Contact",
		"nav.app":          "Control panel",
		"nav.login":        "Sign in",
		"nav.logout":       "Sign out",
		"nav.lang":         "Language",
		"strip.text":       "Faculty PCB showcase · Computer Engineering student projects · CENG413 · Fall 2026",
		"hero.kicker":      "From circuit to cloud",
		"hero.title":       "A software delivery line one student built over a semester",
		"hero.lead":        "This site is a working example of what we learned in CENG413: a Docker image, Kubernetes probes, configuration through environment variables and a CI/CD pipeline with quality gates.",
		"hero.cta.chat":    "Try the chat",
		"hero.cta.app":     "Control panel",
		"hero.img.alt":     "Drawing of a navy printed circuit board with crimson traces and a microchip",
		"console.title":    "live console",
		"console.badge":    "simulated",
		"console.note":     "This panel does not show real system data; the lines are sample status messages generated in the browser.",
		"intro.title":      "About the department and the course",
		"intro.lead":       "An unofficial project showcase for the Computer Engineering department, made by a Software Engineering student taking CENG413. The content is based on the work done in the course during the semester.",
		"intro.c1.title":   "Containers",
		"intro.c1.text":    "Multi-stage Dockerfile, pinned versions, a non-root user and a health check.",
		"intro.c2.title":   "Kubernetes",
		"intro.c2.text":    "Readiness and liveness probes, resource limits, configuration with ConfigMap and Secret.",
		"intro.c3.title":   "CI/CD and DevSecOps",
		"intro.c3.text":    "Lint, tests, SAST, secret and dependency scans: a red gate means no release.",
		"chat.title":       "AI chat",
		"chat.lead":        "Questions are answered through the platform AI gateway. Answers can be wrong; this is not official information.",
		"chat.disabled":    "AI not configured. This page works once the AI Gateway is turned on for the service.",
		"chat.model":       "Model",
		"chat.placeholder": "Type a question…",
		"chat.send":        "Send",
		"chat.thinking":    "Waiting for the answer…",
		"chat.error":       "Could not get an answer. Please try again later.",
		"chat.nojs":        "The chat needs JavaScript.",
		"mail.title":       "Contact",
		"mail.lead":        "Leave a message about the project.",
		"mail.disabled":    "Contact form disabled: the platform mail gateway is not configured.",
		"mail.norecipient": "Contact form disabled: no recipient address (CONTACT_TO) is set.",
		"mail.name":        "Your name",
		"mail.email":       "Your email",
		"mail.message":     "Your message",
		"mail.send":        "Send",
		"mail.sent":        "Thank you, your message was sent.",
		"mail.invalid":     "Please enter your name, a valid email address and a message of at least 10 characters.",
		"mail.failed":      "The message could not be sent right now. Please try again later.",
		"mail.ratelimit":   "Too many attempts. Please try again in a few minutes.",
		"app.title":        "Control panel",
		"app.lead":         "Components linked to this service. Only whether a setting is present is shown; values are never shown.",
		"app.signedin":     "Signed in as",
		"app.component":    "Component",
		"app.keys":         "Environment variables",
		"app.status":       "Status",
		"app.linked":       "linked",
		"app.notlinked":    "not linked",
		"app.partial":      "incomplete",
		"app.postgres":     "PostgreSQL database",
		"app.redis":        "Redis cache",
		"app.rustfs":       "RustFS object storage",
		"app.ai":           "AI Gateway",
		"app.mail":         "Mail gateway",
		"app.sso":          "Sign-in (SSO)",
		"footer.note":      "Unofficial student demo. Not affiliated with Okan University.",
		"footer.course":    "CENG413 term project",
		"notfound.title":   "Page not found",
		"notfound.text":    "The page you are looking for does not exist. You can go back to the home page.",
	},
}
