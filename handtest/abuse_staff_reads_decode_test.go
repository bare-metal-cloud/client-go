package handtest

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

// abuse_staff_reads_decode_test.go — BAR-9718 re-review (Zakaria's BAR-9727
// changes-requested): the rebased abuse SDK must carry the two staff-written
// fields on models.AppAbuseReport — ticket and evidence_checked_at — that the
// backend branch (bar-8409-abuse-staff-api-sdk-cli) declares on the existing
// def. The first rebase rebuilt the spec from main plus only the NEW paths,
// so the existing def silently lost both fields: staff users could record a
// check/dismissal but could not read back what was recorded (queue item,
// check response, dismiss response). This test pins all three staff reads.
//
// Lives in handtest/ (scripts/generate.sh never wipes this directory)
// because the generated test/ stubs skip every subtest and are wiped on
// each regen. Red without the two spec fields (compile error on Ticket /
// EvidenceCheckedAt), green with them — exactly the probe results recorded
// on BAR-9727.
const (
	staffTicket        = "OPS-4409"
	staffEvidenceStamp = "2026-12-04T12:00:00Z"
)

func abuseStaffServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/admin/abuse/reports", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("list: got method %s, want GET", r.Method)
		}
		report := fmt.Sprintf(`{"id":7,"address":"203.0.113.9","category":"spam","details":"abuse details","evidence_url":"https://example.invalid/ev","org_id":42,"reporter_email":"victim@example.invalid","source":"console","status":"open","staff_user_id":9001,"ticket":%q,"evidence_checked_at":%q}`, staffTicket, staffEvidenceStamp)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"reports":[` + report + `],"total":1}`))
	})
	for _, route := range []struct{ path, status string }{
		{"/admin/abuse/reports/7/check", "reviewing"},
		{"/admin/abuse/reports/7/dismiss", "dismissed"},
	} {
		path, status := route.path, route.status
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("%s: got method %s, want POST", path, r.Method)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(fmt.Sprintf(`{"id":7,"address":"203.0.113.9","category":"spam","details":"abuse details","evidence_url":"https://example.invalid/ev","org_id":42,"reporter_email":"victim@example.invalid","source":"console","status":%q,"staff_user_id":9001,"ticket":%q,"evidence_checked_at":%q}`, status, staffTicket, staffEvidenceStamp)))
		})
	}
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func TestAbuseStaffReadsDecodeTicketAndEvidenceCheckedAt(t *testing.T) {
	server := abuseStaffServer(t)
	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	client := openapiclient.NewAPIClient(cfg)
	ctx := context.Background()

	assertBoth := func(stage string, rep *openapiclient.ModelsAppAbuseReport) {
		t.Helper()
		if rep.Ticket == nil || *rep.Ticket != staffTicket {
			t.Errorf("%s: Ticket = %v (nil or unset), want %q — ticket field lost from models.AppAbuseReport", stage, rep.Ticket, staffTicket)
		}
		if rep.EvidenceCheckedAt == nil || *rep.EvidenceCheckedAt != staffEvidenceStamp {
			t.Errorf("%s: EvidenceCheckedAt = %v (nil or unset), want %q — evidence_checked_at field lost from models.AppAbuseReport", stage, rep.EvidenceCheckedAt, staffEvidenceStamp)
		}
	}

	list, _, err := client.AbuseAPI.GetAdminAbuseReports(ctx).Execute()
	if err != nil {
		t.Fatalf("GetAdminAbuseReports: %v", err)
	}
	if len(list.Reports) != 1 {
		t.Fatalf("GetAdminAbuseReports: got %d reports, want 1", len(list.Reports))
	}
	assertBoth("queue item", &list.Reports[0])

	checked, _, err := client.AbuseAPI.PostAdminAbuseReportsIdCheck(ctx, 7).Body(map[string]interface{}{"ticket": staffTicket}).Execute()
	if err != nil {
		t.Fatalf("PostAdminAbuseReportsIdCheck: %v", err)
	}
	assertBoth("check response", checked)

	dismissed, _, err := client.AbuseAPI.PostAdminAbuseReportsIdDismiss(ctx, 7).Body(map[string]interface{}{"decision_reason": "handled out of band"}).Execute()
	if err != nil {
		t.Fatalf("PostAdminAbuseReportsIdDismiss: %v", err)
	}
	assertBoth("dismiss response", dismissed)
}
