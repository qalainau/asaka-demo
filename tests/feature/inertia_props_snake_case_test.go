package feature_test

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"testing"

	"github.com/qalainau/asaka-demo/admin"
	"github.com/qalainau/asaka-demo/tests"
	"go.laravel.com/db"
)

var demoSnakeCaseKeyRe = regexp.MustCompile(`^[a-z0-9]+(_[a-z0-9]+)*$`)

// Exempted Inertia prop subtrees whose keys are dynamic user/app data rather than
// Asaka protocol keys. Keep this list minimal and always include a reason.
var demoSnakeCaseExemptions = map[string]string{
	"records":            "database rows keyed by application column names",
	"record":             "single database row keyed by application column names",
	"record_meta":        "index map keyed by record primary keys (or per-action map keyed by app action names)",
	"actions":            "map keyed by app-defined action names",
	"translations":       "i18n message catalog keyed by frontend i18n keys",
	"label_translations": "app-defined label translation dictionary",
	"relation_options":   "map keyed by app-defined relation field names",
	"filters":            "map keyed by app-defined filter names",
	"active_filters":     "map keyed by app-defined dashboard filter names",
	"summaries":          "map keyed by app-defined column names",
	"summary_details":    "map keyed by app-defined column names",
	"group_summaries":    "map keyed by runtime group values",
	"initial_values":     "form values keyed by app-defined field names",
	"state":              "custom page state keyed by app-defined field names",
	"cells":              "system page table cells keyed by column key",
	"colors":             "badge color map keyed by app-defined enum/status values",
	"labels":             "badge label map keyed by app-defined enum/status values",
}

func assertDemoSnakeCaseProps(t *testing.T, route, path string, v any) {
	t.Helper()
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			if !demoSnakeCaseKeyRe.MatchString(k) {
				t.Errorf("Inertia prop key %q at %s (route %s) is not snake_case (must match %s). Rename the prop key to snake_case in Go and the React page; if this subtree holds user/app data, document it in demoSnakeCaseExemptions.", k, path, route, demoSnakeCaseKeyRe.String())
			}
			if _, exempt := demoSnakeCaseExemptions[k]; exempt {
				continue
			}
			assertDemoSnakeCaseProps(t, route, path+"."+k, val)
		}
	case []any:
		for _, item := range x {
			assertDemoSnakeCaseProps(t, route, path+"[]", item)
		}
	}
}

func TestAllDemoInertiaRoutesUseSnakeCaseProps(t *testing.T) {
	client := tests.New(t)
	conn := db.From(client.Context())

	routes := []string{"/", admin.Demo.Prefix}
	for _, res := range admin.Demo.Resources {
		base := admin.Demo.Prefix + "/" + res.Slug
		routes = append(routes, base)
		if res.Policy.CanCreate == nil {
			routes = append(routes, base+"/create")
		}
		var id int64
		if err := conn.QueryRowContext(client.Context(), fmt.Sprintf(`SELECT id FROM "%s" ORDER BY id ASC LIMIT 1`, res.Table)).Scan(&id); err == nil && id > 0 {
			if res.HasViewPage {
				routes = append(routes, fmt.Sprintf("%s/%d", base, id))
			}
			if res.Policy.CanUpdate == nil {
				routes = append(routes, fmt.Sprintf("%s/%d/edit", base, id))
			}
		}
	}
	for _, page := range admin.Demo.Pages {
		routes = append(routes, admin.Demo.Prefix+"/pages/"+page.Slug)
	}

	// Read the current Inertia asset version from the initial HTML shell (Inertia v3 script tag or v2 data-page attr).
	htmlBody := client.Get("/").AssertOK().Body
	var rawBoot string
	if m := regexp.MustCompile(`<script[^>]*data-page="app"[^>]*>([\s\S]*?)</script>`).FindStringSubmatch(htmlBody); len(m) >= 2 {
		rawBoot = m[1]
	} else if m := regexp.MustCompile(`data-page="([^"]+)"`).FindStringSubmatch(htmlBody); len(m) >= 2 {
		rawBoot = html.UnescapeString(m[1])
	} else {
		t.Fatalf("could not find Inertia page JSON on /")
	}
	var boot struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(rawBoot), &boot); err != nil {
		t.Fatalf("decode boot data-page: %v", err)
	}

	for _, route := range routes {
		req := client.WithHeader("X-Inertia", "true")
		if boot.Version != "" {
			req = req.WithHeader("X-Inertia-Version", boot.Version)
		}
		res := req.Get(route).AssertOK()
		var payload struct {
			Component string         `json:"component"`
			Props     map[string]any `json:"props"`
		}
		if err := json.Unmarshal([]byte(res.Body), &payload); err != nil {
			t.Fatalf("%s: decode Inertia JSON: %v", route, err)
		}
		assertDemoSnakeCaseProps(t, route+" ("+payload.Component+")", "props", payload.Props)
	}
}
