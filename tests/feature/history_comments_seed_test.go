package feature_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"go.laravel.com/db"

	"github.com/qalainau/asaka-demo/tests"
)

func TestSeedPopulatesHistoryCommentsAndMenuPages(t *testing.T) {
	c := tests.New(t).Seed("database")
	ctx := c.Context()

	var topOrderID, firstOrderID, topCustomerID int64
	if err := db.From(ctx).QueryRowContext(ctx, `SELECT MAX("id"), MIN("id") FROM "orders"`).Scan(&topOrderID, &firstOrderID); err != nil {
		t.Fatal(err)
	}
	if err := db.From(ctx).QueryRowContext(ctx, `SELECT "id" FROM "customers" ORDER BY "total_sales" DESC, "id" ASC LIMIT 1`).Scan(&topCustomerID); err != nil {
		t.Fatal(err)
	}

	c.Get("/admin/pages/record-history").AssertOK().AssertSee("Record History Pulse")
	c.Get("/admin/pages/comments").AssertOK().AssertSee("Live Collaboration Pulse")

	histResp := c.Get(fmt.Sprintf("/admin/orders/%d/history", topOrderID)).AssertOK()
	var histPayload struct {
		Data []struct {
			ID         int64  `json:"id"`
			Action     string `json:"action"`
			Restorable bool   `json:"restorable"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(histResp.Body), &histPayload); err != nil {
		t.Fatalf("unmarshal history: %v", err)
	}
	if len(histPayload.Data) < 4 {
		t.Fatalf("expected >= 4 history entries on order %d, got %d", topOrderID, len(histPayload.Data))
	}

	stateResp := c.Get(fmt.Sprintf("/admin/_collab/state?target=orders/%d", topOrderID)).AssertOK()
	var statePayload struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(stateResp.Body), &statePayload); err != nil {
		t.Fatalf("unmarshal collab state: %v", err)
	}
	if statePayload.Version == "" {
		t.Fatalf("expected non-empty version on order %d", topOrderID)
	}

	// Older superseded entry triggers 409 conflict without force; latest entry restores cleanly.
	c.PostJSON(
		fmt.Sprintf("/admin/orders/%d/history/%d/restore", topOrderID, histPayload.Data[2].ID),
		map[string]any{"expected_version": statePayload.Version, "force": false},
	).AssertStatus(409)
	c.PostJSON(
		fmt.Sprintf("/admin/orders/%d/history/%d/restore", topOrderID, histPayload.Data[0].ID),
		map[string]any{"expected_version": statePayload.Version, "force": false},
	).AssertOK()

	for _, url := range []string{
		fmt.Sprintf("/admin/_collab/comments?target=orders/%d", topOrderID),
		fmt.Sprintf("/admin/_collab/comments?target=orders/%d", topOrderID-12),
		fmt.Sprintf("/admin/_collab/comments?target=orders/%d", firstOrderID),
		fmt.Sprintf("/admin/_collab/comments?target=customers/%d", topCustomerID),
		"/admin/_collab/comments?target=page:comments",
		"/admin/_collab/comments?target=page:record-history",
		"/admin/_collab/comments?target=page:settings",
	} {
		resp := c.Get(url).AssertOK()
		var payload struct {
			Comments []map[string]any `json:"comments"`
			Mentions []map[string]any `json:"mentions"`
		}
		if err := json.Unmarshal([]byte(resp.Body), &payload); err != nil {
			t.Fatalf("%s unmarshal: %v", url, err)
		}
		if len(payload.Comments) == 0 {
			t.Fatalf("%s expected seeded comments, got 0", url)
		}
		if len(payload.Mentions) < 4 {
			t.Fatalf("%s expected >= 4 @mention candidates, got %d", url, len(payload.Mentions))
		}
	}
}
