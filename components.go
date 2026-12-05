package main

import (
	"net/http"
	"os"
)

// The control panel lists linked components from the presence of their
// environment variables. It reports only whether each key is set — the value
// of a variable is never read into the page.

type envKey struct {
	Name string
	Set  bool
}

type componentRow struct {
	LabelKey string // i18n key
	Keys     []envKey
	State    string // "linked", "partial", "notlinked"
}

type appPageView struct {
	Components []componentRow
	Platform   []componentRow
}

var rustfsKeys = []string{
	"RUSTFS_ENDPOINT", "RUSTFS_PORT", "RUSTFS_USE_SSL",
	"RUSTFS_ACCESS_KEY", "RUSTFS_SECRET_KEY", "RUSTFS_BUCKET",
}

func componentStatus(labelKey string, lookup func(string) bool, names ...string) componentRow {
	row := componentRow{LabelKey: labelKey}
	set := 0
	for _, n := range names {
		ok := lookup(n)
		if ok {
			set++
		}
		row.Keys = append(row.Keys, envKey{Name: n, Set: ok})
	}
	switch {
	case set == len(names):
		row.State = "linked"
	case set == 0:
		row.State = "notlinked"
	default:
		row.State = "partial"
	}
	return row
}

func envPresent(name string) bool {
	v, ok := os.LookupEnv(name)
	return ok && v != ""
}

func buildAppView(lookup func(string) bool) appPageView {
	return appPageView{
		Components: []componentRow{
			componentStatus("app.postgres", lookup, "DATABASE_URL"),
			componentStatus("app.redis", lookup, "REDIS_URL"),
			componentStatus("app.rustfs", lookup, rustfsKeys...),
		},
		Platform: []componentRow{
			componentStatus("app.ai", lookup, "VK_LLM_API_KEY", "VK_LLM_BASE_URL"),
			componentStatus("app.mail", lookup, "VK_MAIL_API_URL", "VK_MAIL_TOKEN"),
			componentStatus("app.sso", lookup, "VK_AUTH_URL", "VK_AUTH_PATH"),
		},
	}
}

func (s *server) handleApp(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "app", "app", buildAppView(envPresent))
}
