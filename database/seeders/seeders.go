package seeders

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	conn := db.From(ctx)

	var count int64
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM "customers"`).Scan(&count); err == nil && count > 0 {
		if err := seedDemoHistory(ctx); err != nil {
			return err
		}
		return seedDemoComments(ctx)
	}

	now := time.Now()
	customers := []struct {
		company, contact, email, rank string
		sales                         int64
		notes                         string
	}{
		{"Apex Industrial Supply", "Kenji Takahashi", "kenji@apex-supply.example.com", "vip", 148000, "Net-30 billing. Monthly recurring bulk orders."},
		{"Pacific Robotics Corp", "Elena Rostova", "elena@pacific-robotics.example.com", "vip", 112500, "Priority air freight for custom CNC parts."},
		{"Northwind Logistics LLC", "Marcus Vance", "marcus@northwind-logi.example.com", "standard", 64000, "Call warehouse Dock B 24h before delivery."},
		{"Summit Construction Group", "David Miller", "david@summit-build.example.com", "vip", 189000, "Direct-to-jobsite pallet shipments."},
		{"Heartland Packaging Co", "Rachel Green", "rachel@heartland-pkg.example.com", "standard", 39500, "Quarterly corrugated box contract."},
		{"Frontier Electronics Inc", "Liam O'Connor", "liam@frontier-elec.example.com", "standard", 52000, "Requires PDF invoice emailed to AP."},
		{"Vanguard Precision Labs", "Sophia Patel", "sophia@vanguard-labs.example.com", "vip", 98000, "Include ISO-9001 inspection certificate."},
		{"Verdant AgriTech", "Lucas Meyer", "lucas@verdant-agri.example.com", "lead", 12000, "New referral — onboarding next month."},
		{"Keystone Trading Partners", "Chloe Brooks", "chloe@keystone-tp.example.com", "standard", 46000, "Reseller pricing tier applied."},
		{"Meridian Tech Systems", "Noah Kim", "noah@meridian-ts.example.com", "lead", 8500, "Pilot order in evaluation."},
	}

	for _, c := range customers {
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO "customers" ("company_name","contact_name","email","rank","total_sales","notes","created_at","updated_at") VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			c.company, c.contact, c.email, c.rank, c.sales, c.notes, now, now,
		); err != nil {
			return err
		}
	}

	// Fast PostgreSQL set-based generation of 10,000 realistic order rows
	_, err := conn.ExecContext(ctx, `
WITH customer_names(idx, name) AS (
  VALUES
    (0, 'Apex Industrial Supply'),
    (1, 'Pacific Robotics Corp'),
    (2, 'Northwind Logistics LLC'),
    (3, 'Summit Construction Group'),
    (4, 'Heartland Packaging Co'),
    (5, 'Frontier Electronics Inc'),
    (6, 'Vanguard Precision Labs'),
    (7, 'Verdant AgriTech'),
    (8, 'Keystone Trading Partners'),
    (9, 'Meridian Tech Systems')
),
seed_rows AS (
  SELECT
    g,
    c."id" AS customer_id,
    cn.name AS customer_name,
    (ARRAY[
      'Aluminum Extrusion A-400 (50 pcs)',
      'SUS304 Hex Bolt Kit (200 boxes)',
      'Heavy-Duty Pallet 1100x1100 (40 units)',
      'Thermal Insulation Panel 20mm (120 sheets)',
      'Custom 4-Tier Steel Rack (15 units)',
      'Industrial Stretch Film (80 rolls)',
      'Precision Bearing B-12 (300 pcs)'
    ])[1 + (g % 7)] AS item_summary,
    (ARRAY['pending','processing','shipped','completed','cancelled'])[1 + (g % 5)] AS status,
    (1200 + ((g * 371) % 24000))::bigint AS amount,
    GREATEST(1, (g % 5) + 1) AS primary_qty
  FROM generate_series(1, 10000) AS g
  JOIN customer_names cn ON cn.idx = (g % 10)
  LEFT JOIN "customers" c ON c."company_name" = cn.name
)
INSERT INTO "orders" ("order_number", "customer_id", "customer_name", "item_summary", "status", "amount", "line_items", "due_date", "notes", "created_at", "updated_at")
SELECT
  'ORD-2026-' || lpad((10000 + s.g)::text, 5, '0'),
  s.customer_id,
  s.customer_name,
  s.item_summary,
  s.status,
  s.amount,
  jsonb_build_array(
    jsonb_build_object(
      'sku', 'SKU-' || lpad(((s.g % 900) + 100)::text, 3, '0'),
      'name', s.item_summary,
      'qty', s.primary_qty,
      'unit_price', GREATEST(1, ROUND((s.amount * 0.70) / s.primary_qty)::bigint)
    ),
    jsonb_build_object(
      'sku', 'ACC-' || lpad(((s.g % 800) + 200)::text, 3, '0'),
      'name', 'Packaging & Calibration Kit',
      'qty', 1,
      'unit_price', GREATEST(1, s.amount - (s.primary_qty * GREATEST(1, ROUND((s.amount * 0.70) / s.primary_qty)::bigint)))
    )
  ),
  to_char(CURRENT_DATE + ((s.g % 45) - 10) * interval '1 day', 'YYYY-MM-DD'),
  'Live demo order #' || s.g,
  NOW() - ((s.g % 90) * interval '1 hour'),
  NOW()
FROM seed_rows s
`)
	if err != nil {
		return err
	}

	if err := seedDemoHistory(ctx); err != nil {
		return err
	}
	return seedDemoComments(ctx)
}

type seededOrderSnapshot struct {
	ID          int64
	OrderNumber string
	Status      string
	Amount      int64
	DueDate     string
	Notes       string
}

func loadShowcaseOrders(ctx context.Context) ([]seededOrderSnapshot, error) {
	conn := db.From(ctx)
	rows, err := conn.QueryContext(ctx, `
		SELECT "id", "order_number", "status", "amount", "due_date", "notes"
		FROM (
			(SELECT "id", "order_number", "status", "amount", "due_date", "notes" FROM "orders" ORDER BY "id" DESC LIMIT 25)
			UNION
			(SELECT "id", "order_number", "status", "amount", "due_date", "notes" FROM "orders" ORDER BY "id" ASC LIMIT 1)
		) sub
		ORDER BY "id" DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []seededOrderSnapshot
	for rows.Next() {
		var o seededOrderSnapshot
		if err := rows.Scan(&o.ID, &o.OrderNumber, &o.Status, &o.Amount, &o.DueDate, &o.Notes); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

type changePair struct {
	Old any `json:"old"`
	New any `json:"new"`
}

func mustChangesJSON(m map[string]changePair) string {
	raw, _ := json.Marshal(m)
	return string(raw)
}

func priorAmountChain(cur int64) (initial, mid int64) {
	if cur > 1200 {
		return cur - 850, cur - 300
	}
	return cur + 650, cur + 250
}

func priorDueDate(cur string) string {
	if t, err := time.Parse("2006-01-02", cur); err == nil {
		return t.AddDate(0, 0, -4).Format("2006-01-02")
	}
	return time.Now().AddDate(0, 0, 5).Format("2006-01-02")
}

func priorStatus(cur string) string {
	switch cur {
	case "completed":
		return "shipped"
	case "shipped":
		return "processing"
	case "processing":
		return "pending"
	case "cancelled":
		return "pending"
	default:
		return "processing"
	}
}

func seedDemoHistory(ctx context.Context) error {
	conn := db.From(ctx)

	var tableName sql.NullString
	if err := conn.QueryRowContext(ctx, `SELECT to_regclass('activity_logs')`).Scan(&tableName); err != nil || !tableName.Valid {
		return nil
	}

	orders, err := loadShowcaseOrders(ctx)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	hasOrderHistory := func(recID int64) bool {
		var c int64
		return conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM "activity_logs" WHERE "resource_slug" = 'orders' AND "record_id" = $1`, recID).Scan(&c) == nil && c > 0
	}
	insertLog := func(slug string, recordID *int64, action, summary string, createdAt time.Time, changes *string) error {
		_, err := conn.ExecContext(ctx,
			`INSERT INTO "activity_logs" ("resource_slug", "record_id", "action", "summary", "created_at", "changes") VALUES ($1, $2, $3, $4, $5, $6)`,
			slug, recordID, action, summary, createdAt, changes,
		)
		return err
	}

	for idx, o := range orders {
		if hasOrderHistory(o.ID) {
			continue
		}
		baseOffset := time.Duration(idx*7) * time.Minute
		recID := o.ID
		initAmt, midAmt := priorAmountChain(o.Amount)
		stageNote := "Freight rate locked with regional carrier; staging pallets at Dock B."

		if err := insertLog(
			"orders", &recID, "created",
			fmt.Sprintf("Created Order #%d (%s)", o.ID, o.OrderNumber),
			now.Add(-6*time.Hour-baseOffset),
			nil,
		); err != nil {
			return err
		}

		if idx < 5 {
			older := mustChangesJSON(map[string]changePair{
				"amount": {Old: initAmt, New: midAmt},
				"notes":  {Old: "EDI purchase order imported; awaiting warehouse slot confirmation.", New: stageNote},
			})
			if err := insertLog(
				"orders", &recID, "updated",
				fmt.Sprintf("Updated Order #%d (%s) — adjusted carrier freight quote", o.ID, o.OrderNumber),
				now.Add(-3*time.Hour-baseOffset),
				&older,
			); err != nil {
				return err
			}
		}

		latestForm := mustChangesJSON(map[string]changePair{
			"amount": {Old: midAmt, New: o.Amount},
			"notes":  {Old: stageNote, New: o.Notes},
		})
		if err := insertLog(
			"orders", &recID, "updated",
			fmt.Sprintf("Updated Order #%d (%s) — finalized pallet count and delivery notes", o.ID, o.OrderNumber),
			now.Add(-48*time.Minute-baseOffset),
			&latestForm,
		); err != nil {
			return err
		}

		var inlineChanges, inlineSummary string
		if o.Status == "pending" && o.DueDate != "" {
			inlineChanges = mustChangesJSON(map[string]changePair{
				"due_date": {Old: priorDueDate(o.DueDate), New: o.DueDate},
			})
			inlineSummary = fmt.Sprintf("Inline updated Order #%d (%s) — confirmed delivery window", o.ID, o.OrderNumber)
		} else {
			prevSt := priorStatus(o.Status)
			inlineChanges = mustChangesJSON(map[string]changePair{
				"status": {Old: prevSt, New: o.Status},
			})
			inlineSummary = fmt.Sprintf("Inline updated Order #%d (%s) — status %s → %s", o.ID, o.OrderNumber, prevSt, o.Status)
		}
		if err := insertLog(
			"orders", &recID, "inline_updated",
			inlineSummary,
			now.Add(-14*time.Minute-baseOffset),
			&inlineChanges,
		); err != nil {
			return err
		}
	}

	custLogRows, err := conn.QueryContext(ctx, `SELECT "id", "total_sales" FROM "customers" ORDER BY "total_sales" DESC, "id" ASC LIMIT 3`)
	if err == nil {
		type custLogSnap struct {
			id    int64
			sales int64
		}
		var custs []custLogSnap
		for custLogRows.Next() {
			var cs custLogSnap
			if custLogRows.Scan(&cs.id, &cs.sales) == nil {
				custs = append(custs, cs)
			}
		}
		custLogRows.Close()
		for i, cs := range custs {
			var existing int64
			if conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM "activity_logs" WHERE "resource_slug" = 'customers' AND "record_id" = $1`, cs.id).Scan(&existing) == nil && existing > 0 {
				continue
			}
			cid := cs.id
			custChanges := mustChangesJSON(map[string]changePair{
				"total_sales": {Old: cs.sales - 14500, New: cs.sales},
			})
			if err := insertLog("customers", &cid, "updated", "Updated Customer #"+strconv.FormatInt(cid, 10)+" — Q4 enterprise volume reconciliation", now.Add(-time.Duration(32+i*18)*time.Minute), &custChanges); err != nil {
				return err
			}
		}
	}
	var importCount int64
	if conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM "activity_logs" WHERE "action" = 'import_csv'`).Scan(&importCount) == nil && importCount == 0 {
		if err := insertLog("orders", nil, "import_csv", "Imported 120 distributor restock rows via queued CSV importer", now.Add(-2*time.Hour), nil); err != nil {
			return err
		}
	}

	return nil
}

func seedDemoComments(ctx context.Context) error {
	conn := db.From(ctx)

	var tableName sql.NullString
	if err := conn.QueryRowContext(ctx, `SELECT to_regclass('asaka_comments')`).Scan(&tableName); err != nil || !tableName.Valid {
		return nil
	}

	orders, err := loadShowcaseOrders(ctx)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	hasComments := func(panel, target string) bool {
		var c int64
		return conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM "asaka_comments" WHERE "panel" = $1 AND "target" = $2 AND "tenant" IS NULL`, panel, target).Scan(&c) == nil && c > 0
	}
	insertComment := func(panel, target, authorID, authorName, body string, createdAt, updatedAt time.Time) error {
		_, err := conn.ExecContext(ctx,
			`INSERT INTO "asaka_comments" ("panel", "target", "tenant", "tenant_kind", "author_id", "author_name", "author_avatar", "body", "created_at", "updated_at")
			 VALUES ($1, $2, NULL, '', $3, $4, '', $5, $6, $7)`,
			panel, target, authorID, authorName, body, createdAt, updatedAt,
		)
		return err
	}

	orderThreads := [][]struct {
		authorID, authorName, body string
		ago                        time.Duration
		editedAfter                time.Duration
	}{
		{
			{"staff-kenji", "Kenji Takahashi", "Confirmed pallet staging at Dock B for this shipment. @Elena Rostova can QA attach the mill inspection sheet before carrier pickup?", 95 * time.Minute, 0},
			{"staff-elena", "Elena Rostova", "Mill Test Report and torque calibration log are verified. Cleared for afternoon dispatch.", 62 * time.Minute, 0},
			{"staff-marcus", "Marcus Vance", "Carrier driver checked in — ETA at customer receiving dock is 09:30 tomorrow (updated gate pass #B-14).", 24 * time.Minute, 4 * time.Minute},
		},
		{
			{"staff-marcus", "Marcus Vance", "Customer requested consolidated palletizing with next week's PO; @Kenji Takahashi please confirm whether we hold or split.", 110 * time.Minute, 0},
			{"staff-kenji", "Kenji Takahashi", "Confirmed with procurement — keeping the current schedule and issuing credit adjustment on the follow-up batch.", 44 * time.Minute, 0},
		},
		{
			{"staff-sophia", "Sophia Patel", "ISO-9001 lot traceability certificate uploaded to the customer portal and linked to the packing slip.", 80 * time.Minute, 0},
			{"staff-elena", "Elena Rostova", "Signed POD received from site supervisor. Ready for month-end invoice batch.", 19 * time.Minute, 0},
		},
		{
			{"staff-elena", "Elena Rostova", "Customs commercial invoice checked against HS code 7604.29 — cleared for priority export.", 70 * time.Minute, 0},
		},
		{
			{"staff-kenji", "Kenji Takahashi", "Volume discount tier verified against Q4 distributor agreement. @Sophia Patel thanks for the fast QA sign-off.", 55 * time.Minute, 0},
		},
		{
			{"staff-elena", "Elena Rostova", "First batch CNC brackets passed dimensional check (±0.02mm). @Marcus Vance ready for priority air-freight booking.", 130 * time.Minute, 0},
			{"staff-marcus", "Marcus Vance", "Air waybill booked on JL-062; customer notified with live tracking link.", 38 * time.Minute, 0},
		},
	}

	for i, o := range orders {
		target := fmt.Sprintf("orders/%d", o.ID)
		if hasComments("/admin", target) {
			continue
		}
		thread := orderThreads[i%len(orderThreads)]
		for _, msg := range thread {
			created := now.Add(-msg.ago - time.Duration(i*3)*time.Minute)
			updated := created
			if msg.editedAfter > 0 {
				updated = created.Add(msg.editedAfter)
			}
			if err := insertComment("/admin", target, msg.authorID, msg.authorName, msg.body, created, updated); err != nil {
				return err
			}
		}
	}

	custRows, err := conn.QueryContext(ctx, `SELECT "id", "company_name" FROM "customers" ORDER BY "total_sales" DESC, "id" ASC`)
	if err != nil {
		return err
	}
	type custSnap struct {
		id   int64
		name string
	}
	var customers []custSnap
	for custRows.Next() {
		var c custSnap
		if err := custRows.Scan(&c.id, &c.name); err != nil {
			custRows.Close()
			return err
		}
		customers = append(customers, c)
	}
	custRows.Close()

	for i, c := range customers {
		target := fmt.Sprintf("customers/%d", c.id)
		if hasComments("/admin", target) {
			continue
		}
		t1 := now.Add(-time.Duration(85+i*11) * time.Minute)
		t2 := now.Add(-time.Duration(28+i*5) * time.Minute)
		if err := insertComment("/admin", target, "staff-kenji", "Kenji Takahashi", fmt.Sprintf("Annual SLA review completed for %s. Net-30 credit line renewed for Q1.", c.name), t1, t1); err != nil {
			return err
		}
		if err := insertComment("/admin", target, "staff-sophia", "Sophia Patel", "@Kenji Takahashi Updated their preferred receiving dock window and quality certificate requirements.", t2, t2); err != nil {
			return err
		}
	}

	var formTable sql.NullString
	if err := conn.QueryRowContext(ctx, `SELECT to_regclass('form_demos')`).Scan(&formTable); err == nil && formTable.Valid {
		fRows, err := conn.QueryContext(ctx, `
			SELECT "id" FROM (
				(SELECT "id" FROM "form_demos" ORDER BY "id" DESC LIMIT 3)
				UNION
				(SELECT "id" FROM "form_demos" ORDER BY "id" ASC LIMIT 1)
			) sub ORDER BY "id" DESC
		`)
		if err == nil {
			var formIDs []int64
			for fRows.Next() {
				var fid int64
				if fRows.Scan(&fid) == nil {
					formIDs = append(formIDs, fid)
				}
			}
			fRows.Close()
			for i, fid := range formIDs {
				target := fmt.Sprintf("form-showcase/%d", fid)
				if hasComments("/admin", target) {
					continue
				}
				t1 := now.Add(-time.Duration(65-i*8) * time.Minute)
				t2 := now.Add(-time.Duration(21-i*3) * time.Minute)
				if err := insertComment("/admin", target, "staff-sophia", "Sophia Patel", "Tip: open this form in two browser tabs and type in the Editors & Code tab simultaneously to watch live 3-way rich-text merging over SSE.", t1, t1); err != nil {
					return err
				}
				if err := insertComment("/admin", target, "staff-elena", "Elena Rostova", "@Sophia Patel Reviewed the launch brief and checklist blocks — ready for final sign-off.", t2, t2); err != nil {
					return err
				}
			}
		}
	}

	if !hasComments("/admin", "page:comments") {
		t1 := now.Add(-90 * time.Minute)
		t2 := now.Add(-46 * time.Minute)
		t3 := now.Add(-15 * time.Minute)
		if err := insertComment("/admin", "page:comments", "staff-kenji", "Kenji Takahashi", "Welcome to the Comments & Presence playground! Open this page in a second browser tab to see live presence badges and instant SSE comment sync.", t1, t1); err != nil {
			return err
		}
		if err := insertComment("/admin", "page:comments", "staff-elena", "Elena Rostova", "@Kenji Takahashi Mentioning teammates with @ triggers a real-time notification in the header bell drawer.", t2, t2); err != nil {
			return err
		}
		if err := insertComment("/admin", "page:comments", "staff-marcus", "Marcus Vance", "You can post a reply below right now, edit or delete your own comment, or jump to any Page 1 Order or Customer to see record-level threads.", t3, t3.Add(2*time.Minute)); err != nil {
			return err
		}
	}
	if !hasComments("/admin", "page:record-history") {
		t1 := now.Add(-58 * time.Minute)
		t2 := now.Add(-17 * time.Minute)
		if err := insertComment("/admin", "page:record-history", "staff-sophia", "Sophia Patel", "Every row on Page 1 of Orders has seeded multi-step history. Open Order #10000 and click History to test both 1-click Restore and the 409 conflict dialog.", t1, t1); err != nil {
			return err
		}
		if err := insertComment("/admin", "page:record-history", "staff-kenji", "Kenji Takahashi", "@Sophia Patel Confirmed — restoring an older superseded revision cleanly shows which fields changed later.", t2, t2); err != nil {
			return err
		}
	}
	if !hasComments("/admin", "page:settings") {
		t1 := now.Add(-75 * time.Minute)
		t2 := now.Add(-22 * time.Minute)
		if err := insertComment("/admin", "page:settings", "staff-marcus", "Marcus Vance", "Kept workspace timezone on Asia/Tokyo (JST) so daily warehouse cutoffs align with carrier pickup.", t1, t1); err != nil {
			return err
		}
		if err := insertComment("/admin", "page:settings", "staff-kenji", "Kenji Takahashi", "@Marcus Vance Sounds good — let's enable the daily Slack digest once the Q1 webhook channel goes live.", t2, t2); err != nil {
			return err
		}
	}

	return nil
}
