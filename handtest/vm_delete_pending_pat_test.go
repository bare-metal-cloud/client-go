package handtest

// vm_delete_pending_pat_test.go — BAR-13323 step 3 / BAR-15321: proof that the
// regenerated SDK can delete a pending imported machine with a PAT.
//
// Before client-go#49 (v0.2.23) DELETE /virtual-machines/{id} carried no
// security in the spec, so the generated DeleteVirtualMachinesId sent no
// Authorization header and a PAT caller got 401. The regen added
// CookieAuth + BearerAuth and a typed 200 body
// ({message, is_pending, vm_id, force}).
//
// The stub tests run everywhere and pin the regen contract against a later
// regeneration silently dropping the auth wiring or the typed body. The live
// test runs the real flow against the dev plane and is SKIPPED unless a PAT
// is set in BMC_HANDTEST_PAT.

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

type vmDeleteSeen struct {
	auth, cookie, method, path string
}

func vmDeleteStub(t *testing.T, status int, reply string) (*httptest.Server, *vmDeleteSeen) {
	s := &vmDeleteSeen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		s.auth, s.cookie, s.method, s.path = r.Header.Get("Authorization"), r.Header.Get("Cookie"), r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)
	return srv, s
}

func vmDeleteClient(url string) *openapiclient.APIClient {
	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: url}}
	return openapiclient.NewAPIClient(cfg)
}

//  1. A PAT on the context reaches DELETE /virtual-machines/{id} as a Bearer
//     header (no Cookie), and the typed 200 body decodes.
func TestDeleteVirtualMachineSendsBearerAndTypedPending200(t *testing.T) {
	srv, s := vmDeleteStub(t, http.StatusOK,
		`{"message":"pending machine deleted","is_pending":true,"vm_id":"pending-tok"}`)
	resp, httpResp, err := vmDeleteClient(srv.URL).VirtualMachinesAPI.
		DeleteVirtualMachinesId(patCtx("pat_test"), "pending-tok").Execute()
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if s.auth != "Bearer pat_test" {
		t.Errorf("Authorization = %q, want Bearer pat_test", s.auth)
	}
	if s.cookie != "" {
		t.Errorf("Cookie = %q, want none", s.cookie)
	}
	if s.method != http.MethodDelete || s.path != "/virtual-machines/pending-tok" {
		t.Errorf("wire = %s %s, want DELETE /virtual-machines/pending-tok", s.method, s.path)
	}
	if httpResp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", httpResp.StatusCode)
	}
	if resp == nil {
		t.Fatal("typed 200 response is nil")
	}
	if !resp.GetIsPending() {
		t.Errorf("IsPending = %v, want true", resp.GetIsPending())
	}
	if resp.GetVmId() != "pending-tok" {
		t.Errorf("VmId = %q, want pending-tok", resp.GetVmId())
	}
	if resp.GetMessage() == "" {
		t.Error("Message is empty")
	}
	if resp.HasForce() {
		t.Errorf("Force set (%v) although the stub omitted it", resp.GetForce())
	}
}

// 2. No token on the context: no Authorization header is invented.
func TestDeleteVirtualMachineNoTokenSendsNoAuthorization(t *testing.T) {
	srv, s := vmDeleteStub(t, http.StatusOK, `{"message":"ok","is_pending":true,"vm_id":"pending-tok"}`)
	if _, _, err := vmDeleteClient(srv.URL).VirtualMachinesAPI.
		DeleteVirtualMachinesId(context.Background(), "pending-tok").Execute(); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if s.auth != "" {
		t.Errorf("Authorization = %q, want empty", s.auth)
	}
}

//  3. A second delete answers 404 and comes back as *GenericOpenAPIError
//     carrying the server's {"error": ...} words.
//
//     Regen contract (BAR-18775): the by-id tenant guard (BAR-9542) turned the
//     spec's DELETE /virtual-machines/{id} 403 into an untyped
//     additionalProperties object, so a regenerated client answers a 403 with
//     an untyped map and stops minting DeleteVirtualMachinesId403Response;
//     the 404 is renamed (DeleteVirtualMachinesId404Response). Assert the wire
//     contract — GenericOpenAPIError + the body's words — not a generated
//     type name, so the next regeneration cannot break the test again.
func TestDeleteVirtualMachineSecondDelete404(t *testing.T) {
	words := "machine not found"
	srv, _ := vmDeleteStub(t, http.StatusNotFound, `{"error":"`+words+`"}`)
	_, httpResp, err := vmDeleteClient(srv.URL).VirtualMachinesAPI.
		DeleteVirtualMachinesId(patCtx("pat_test"), "pending-tok").Execute()
	if err == nil {
		t.Fatal("the 404 must be an error")
	}
	apiErr, ok := err.(*openapiclient.GenericOpenAPIError)
	if !ok {
		t.Fatalf("error type %T, want *GenericOpenAPIError", err)
	}
	var body struct {
		Error string `json:"error"`
	}
	if jerr := json.Unmarshal(apiErr.Body(), &body); jerr != nil {
		t.Fatalf("404 body %q does not unmarshal: %v", apiErr.Body(), jerr)
	}
	if body.Error != words {
		t.Errorf("404 body error = %q, want the server's words %q", body.Error, words)
	}
	if apiErr.Model() == nil {
		t.Error("404 model is nil; the client decoded nothing")
	}
	if httpResp == nil || httpResp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %v, want 404", httpResp)
	}
	if !strings.Contains(err.Error(), "404") {
		t.Errorf("Error() = %q, want it to carry the 404 status", err.Error())
	}
}

//  4. Live proof on the dev plane: import by install command twice with the
//     same name answers the same registration token and one pending row;
//     DeleteVirtualMachinesId with a PAT deletes it (200, is_pending true,
//     vm_id = the pending id) and a second delete answers 404.
//
//     Skipped without a token. Set BMC_HANDTEST_PAT (a dev-plane PAT with
//     access to the org in BMC_HANDTEST_ORG_ID); optional BMC_HANDTEST_API_URL
//     (default https://api-dev.low-cost.cloud/api/v1) and BMC_HANDTEST_PROJECT_ID
//     (default "all"). Never log the token or the install command.
func TestDeletePendingImportedMachineLive(t *testing.T) {
	pat := os.Getenv("BMC_HANDTEST_PAT")
	if pat == "" {
		t.Skip("BMC_HANDTEST_PAT not set; live dev-plane proof skipped")
	}
	apiURL := os.Getenv("BMC_HANDTEST_API_URL")
	if apiURL == "" {
		apiURL = "https://api-dev.low-cost.cloud/api/v1"
	}
	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: apiURL}}
	if org := os.Getenv("BMC_HANDTEST_ORG_ID"); org != "" {
		cfg.AddDefaultHeader("X-Org-ID", org)
	}
	project := os.Getenv("BMC_HANDTEST_PROJECT_ID")
	if project == "" {
		project = "all"
	}
	cfg.AddDefaultHeader("X-Project-Id", project)
	client := openapiclient.NewAPIClient(cfg)
	ctx := patCtx(pat)

	name := "handtest13323-" + time.Now().UTC().Format("20060102-150405")
	req := openapiclient.HandlersImportVMRequest{}
	req.SetName(name)

	r1, _, err := client.VirtualMachinesAPI.PostVirtualMachinesImport(ctx).Request(req).Execute()
	if err != nil {
		t.Fatalf("import #1: %v", err)
	}
	tok1, _ := r1["registration_token"].(string)
	cmd1, _ := r1["install_command"].(string)
	if tok1 == "" || cmd1 == "" {
		t.Fatalf("import #1 answered no registration_token/install_command: keys=%v", mapKeys(r1))
	}
	r2, _, err := client.VirtualMachinesAPI.PostVirtualMachinesImport(ctx).Request(req).Execute()
	if err != nil {
		t.Fatalf("import #2: %v", err)
	}
	tok2, _ := r2["registration_token"].(string)
	cmd2, _ := r2["install_command"].(string)
	if tok1 != tok2 || cmd1 != cmd2 {
		t.Fatalf("second import with the same name answered a different token/command (token equal=%v, command equal=%v)", tok1 == tok2, cmd1 == cmd2)
	}

	// The pending row is projected by the install workflow; on the dev
	// plane that can lag tens of seconds behind the 202, so poll briefly.
	var pendingID string
	deadline := time.Now().Add(120 * time.Second)
	for {
		rows, _, err := client.VirtualMachinesAPI.GetVirtualMachines(ctx).Execute()
		if err != nil {
			t.Fatalf("machine list: %v", err)
		}
		pending, id := 0, ""
		for _, row := range rows {
			rid, _ := row["id"].(string)
			if strings.HasPrefix(rid, "pending-") {
				pending++
				id = rid
			}
		}
		if pending == 1 && id == "pending-"+tok1 {
			pendingID = id
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("expected exactly one pending row pending-<token> within 120s, got %d (match=%v)", pending, id == "pending-"+tok1)
		}
		time.Sleep(3 * time.Second)
	}

	resp, httpResp, err := client.VirtualMachinesAPI.DeleteVirtualMachinesId(ctx, pendingID).Execute()
	if err != nil {
		t.Fatalf("DeleteVirtualMachinesId(%q) with PAT: %v", pendingID, err)
	}
	if httpResp.StatusCode != http.StatusOK {
		t.Fatalf("first delete status = %d, want 200", httpResp.StatusCode)
	}
	if !resp.GetIsPending() {
		t.Errorf("first delete IsPending = %v, want true", resp.GetIsPending())
	}
	if resp.GetVmId() != pendingID {
		t.Errorf("first delete VmId = %q, want %q", resp.GetVmId(), pendingID)
	}
	if resp.GetMessage() == "" {
		t.Error("first delete Message is empty")
	}

	_, httpResp, err = client.VirtualMachinesAPI.DeleteVirtualMachinesId(ctx, pendingID).Execute()
	if err == nil || httpResp == nil || httpResp.StatusCode != http.StatusNotFound {
		t.Fatalf("second delete: err=%v status=%v, want 404", err, httpResp)
	}
}

func mapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
