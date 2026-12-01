package security

import (
	"context"
	"strings"
	"testing"

	"github.com/team-memory/team-memory/internal/memory"
	"github.com/team-memory/team-memory/internal/postgres/db"
)

// TestAuditTrail: every sensitive action leaves an audit event with the
// principal and request ID, never memory content; maintainers read only
// their scopes' events; denials are recorded.
func TestAuditTrail(t *testing.T) {
	w := newWorld(t)
	ctx := memory.WithRequestID(context.Background(), "req-audit-1")
	m, err := w.svc.Create(ctx, w.paymentsWriter, memory.CreateInput{Scope: "acme/platform/payments", Kind: "fact",
		Title: "audit me", Content: "distinctive-audit-content"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.Update(ctx, w.paymentsWriter, memory.UpdateInput{ID: m.ID, ExpectedRevision: 1, Content: strp("distinctive-audit-content v2")}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.RequestReview(ctx, w.paymentsMaint, m.ID, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := w.svc.Approve(ctx, portal(w.paymentsMaint), memory.ReviewInput{ID: m.ID, Revision: 2}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.svc.Supersede(ctx, w.paymentsMaint, memory.SupersedeInput{ID: m.ID, ExpectedRevision: 2,
		Replacement: memory.CreateInput{Title: "audit me", Content: "distinctive-replacement-text"}}); err != nil {
		t.Fatal(err)
	}
	// Denials: a writer approving, a reader writing, an outsider probing.
	_, _ = w.svc.Approve(ctx, w.paymentsWriter, memory.ReviewInput{ID: m.ID, Revision: 2})
	_, _ = w.svc.Create(ctx, w.paymentsReader, memory.CreateInput{Scope: "acme/platform/payments", Kind: "fact", Title: "t", Content: "c"})
	_, _ = w.svc.Get(ctx, w.billingWriter, m.ID, "")
	// Scope creation: allowed for the owner, denied for a maintainer whose
	// grant does not cascade.
	if _, created, err := w.svc.EnsureScopeAs(ctx, w.owner, "acme/platform", "project", "ledger", ""); err != nil || !created {
		t.Fatalf("owner create scope: %v %v", created, err)
	}
	_, _, _ = w.svc.EnsureScopeAs(ctx, w.teamMaintainer, "acme/platform", "project", "sneaky", "")

	rows, err := w.db.Admin.Query(context.Background(),
		"SELECT action, outcome, coalesce(actor_id::text, ''), coalesce(request_id, ''), details::text FROM audit_events WHERE request_id = 'req-audit-1'")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var action, outcome, actor, rid, details string
		if err := rows.Scan(&action, &outcome, &actor, &rid, &details); err != nil {
			t.Fatal(err)
		}
		seen[action+"/"+outcome] = true
		if actor == "" {
			t.Errorf("%s has no actor", action)
		}
		if strings.Contains(details, "distinctive-audit-content") || strings.Contains(details, "distinctive-replacement-text") {
			t.Errorf("%s audit details contain memory content: %s", action, details)
		}
	}
	for _, want := range []string{"memory.create/success", "memory.update/success", "memory.review_request/success",
		"memory.approve/success", "memory.supersede/success", "memory.approve/denied", "memory.create/denied", "memory.get/denied",
		"scope.create/success", "scope.create/denied"} {
		if !seen[want] {
			t.Errorf("no audit event %s (saw %v)", want, seen)
		}
	}

	// Maintainers read their own scope's audit; others read nothing.
	if log, err := w.svc.AuditLog(ctx, w.paymentsMaint, "acme/platform/payments", 50); err != nil || len(log) == 0 {
		t.Fatalf("maintainer audit read: %v %d", err, len(log))
	}
	if _, err := w.svc.AuditLog(ctx, w.paymentsWriter, "acme/platform/payments", 50); !is(err, memory.ErrForbidden) {
		t.Fatalf("writer audit read: %v", err)
	}
	if _, err := w.svc.AuditLog(ctx, w.billingWriter, "acme/platform/payments", 50); !is(err, memory.ErrNotFound) {
		t.Fatalf("outsider audit read: %v", err)
	}
	if n := w.count(w.billingWriter, "SELECT count(*) FROM audit_events"); n != 0 {
		t.Fatalf("billing writer sees %d audit rows through SQL", n)
	}
}

// TestAuditTargetIsBounded: a caller cannot size an audit row or put
// arbitrary text in one. A scope reference that is longer than any path, or
// that is neither an id nor a path of slugs, is refused before it is looked
// up, so the refusal leaves no row, and the audit writer caps the target it
// stores.
func TestAuditTargetIsBounded(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	cs := connect(t, w.serve(), w.token(w.nobody))
	long := strings.Repeat("a", 200_000)
	for tool, args := range map[string]map[string]any{
		"memory_create":       {"scope": long, "kind": "fact", "title": "t", "content": "c"},
		"memory_scope_create": {"parent": long, "level": "project", "slug": "x"},
		"memory_search":       {"scope": long, "query": "q"},
	} {
		if out, isErr := call(t, cs, tool, args); !isErr || errCode(out) != "invalid_argument" {
			t.Errorf("%s with an oversized scope: %v", tool, out)
		}
	}
	for _, ref := range []string{"acme/\x00", "Acme/Platform", "acme//platform", "acme/platform payments", "acme/-x", "acme/é",
		strings.Repeat("a", 64), "../acme", "acme/%2e%2e"} {
		if out, isErr := call(t, cs, "memory_create", map[string]any{"scope": ref, "kind": "fact", "title": "t", "content": "c"}); !isErr || errCode(out) != "invalid_argument" {
			t.Errorf("malformed scope %q: %v", ref, out)
		}
	}
	// Padding is trimmed before the checks, and an id in any spelling
	// uuid.Parse accepts is still an id.
	for _, ref := range []string{" /acme/nope/ ", strings.Repeat(" ", 5000) + "nope", "\t\n\v\f\r\u0085\u2028nope\u00a0",
		strings.Repeat("\u00a0", 400) + "nope", "00000000-0000-4000-8000-000000000000", "{00000000-0000-4000-8000-000000000000}"} {
		for tool, args := range map[string]map[string]any{
			"memory_create":       {"scope": ref, "kind": "fact", "title": "t", "content": "c"},
			"memory_scope_create": {"parent": ref, "level": "project", "slug": "x"},
		} {
			if out, isErr := call(t, cs, tool, args); !isErr || errCode(out) != "not_found" {
				t.Errorf("%s with the well-formed unknown scope %q: %v", tool, ref, out)
			}
		}
	}
	// A path of the greatest depth and slug length is still looked up.
	deepest := strings.TrimSuffix(strings.Repeat(strings.Repeat("a", 63)+"/", 16), "/")
	if out, isErr := call(t, cs, "memory_create", map[string]any{"scope": deepest, "kind": "fact", "title": "t", "content": "c"}); !isErr || errCode(out) != "not_found" {
		t.Errorf("longest possible path: %v", out)
	}
	if err := memory.InsertAudit(ctx, db.New(w.db.Admin), memory.AuditEvent{Action: "test.bound", TargetType: "scope", TargetID: long + "é"}); err != nil {
		t.Fatal(err)
	}
	var longest int
	if err := w.db.Admin.QueryRow(ctx, "SELECT max(length(target_id)) FROM audit_events").Scan(&longest); err != nil {
		t.Fatal(err)
	}
	if longest != len(deepest) {
		t.Fatalf("longest audit target is %d characters, want %d", longest, len(deepest))
	}
	// What a denial row holds is the reference without its padding: an id
	// or a path of slugs.
	var denials, odd int
	if err := w.db.Admin.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE target_id !~ '^[a-z0-9{}/-]+$')
		FROM audit_events WHERE outcome = 'denied' AND target_type = 'scope'`).Scan(&denials, &odd); err != nil || denials == 0 || odd != 0 {
		t.Fatalf("%d of %d denial rows hold something other than an id or a path (%v)", odd, denials, err)
	}
}
