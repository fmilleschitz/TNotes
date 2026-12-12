package licenseportal

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/fmilleschitz/TNotes/internal/license"
)

func TestLicensePortal_SeatQuotaAndOfflineEd25519Verification(t *testing.T) {
	pub, priv, err := license.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	store := NewMemoryStore()
	srv, err := NewServer(store, priv, "secret-admin-token")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	doReq := func(method, path string, body any, withAuth bool) *http.Response {
		t.Helper()
		var reader io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			reader = bytes.NewReader(b)
		}
		req, err := http.NewRequest(method, ts.URL+path, reader)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if withAuth {
			req.Header.Set("Authorization", "Bearer secret-admin-token")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	// 1. Unauthorized call rejected
	unauth := doReq(http.MethodGet, "/api/orgs", nil, false)
	_ = unauth.Body.Close()
	if unauth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without admin token, got %d", unauth.StatusCode)
	}

	// 2. Create organization with 2 seats — caller-supplied unsafe ID must be ignored (SEC-05).
	expiry := time.Now().UTC().AddDate(1, 0, 0).Truncate(time.Second)
	createResp := doReq(http.MethodPost, "/api/orgs", map[string]any{
		"id":        `evil"; filename="pwned`,
		"name":      "Contoso Docs AG",
		"domain":    "contoso.example",
		"maxSeats":  2,
		"expiresAt": expiry,
		"features":  []string{license.FeatureTeamWorkspaces, license.FeaturePDFExport},
	}, true)
	defer func() { _ = createResp.Body.Close() }()
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 creating org, got %d", createResp.StatusCode)
	}
	var org Organization
	if err := json.NewDecoder(createResp.Body).Decode(&org); err != nil {
		t.Fatal(err)
	}
	if org.ID == "" || org.ID == `evil"; filename="pwned` {
		t.Fatalf("expected server-generated org ID, got %q", org.ID)
	}

	// 3. Assign 2 seats -> succeed; 3rd seat -> 409 Conflict (quota enforced!)
	var seat1 Seat
	resp1 := doReq(http.MethodPost, "/api/orgs/"+org.ID+"/seats", map[string]string{
		"email": "alice@contoso.example", "userName": "Alice",
	}, true)
	if resp1.StatusCode != http.StatusCreated {
		t.Fatalf("seat 1 expected 201, got %d", resp1.StatusCode)
	}
	_ = json.NewDecoder(resp1.Body).Decode(&seat1)
	_ = resp1.Body.Close()

	resp2 := doReq(http.MethodPost, "/api/orgs/"+org.ID+"/seats", map[string]string{
		"email": "bob@contoso.example", "userName": "Bob",
	}, true)
	_ = resp2.Body.Close()
	if resp2.StatusCode != http.StatusCreated {
		t.Fatalf("seat 2 expected 201, got %d", resp2.StatusCode)
	}

	resp3 := doReq(http.MethodPost, "/api/orgs/"+org.ID+"/seats", map[string]string{
		"email": "carol@contoso.example", "userName": "Carol",
	}, true)
	_ = resp3.Body.Close()
	if resp3.StatusCode != http.StatusConflict {
		t.Fatalf("seat 3 expected 409 seat limit reached, got %d", resp3.StatusCode)
	}

	// 4. Download seat-bound offline license and verify with Ed25519 public key
	licResp := doReq(http.MethodGet, "/api/orgs/"+org.ID+"/seats/"+seat1.ID+"/license", nil, true)
	licBytes, _ := io.ReadAll(licResp.Body)
	_ = licResp.Body.Close()
	if licResp.StatusCode != http.StatusOK {
		t.Fatalf("download seat license expected 200, got %d", licResp.StatusCode)
	}

	verifier, err := license.NewVerifier(pub)
	if err != nil {
		t.Fatal(err)
	}
	verified, err := verifier.Verify(licBytes)
	if err != nil {
		t.Fatalf("offline verification of portal-issued license failed: %v", err)
	}
	if verified.Organization != "Contoso Docs AG" || verified.SeatEmail != "alice@contoso.example" || !verified.HasFeature(license.FeaturePDFExport) {
		t.Fatalf("unexpected verified license payload: %+v", verified)
	}

	// 5. Revoke seat 1 -> Carol can now be assigned
	revResp := doReq(http.MethodDelete, "/api/orgs/"+org.ID+"/seats/"+seat1.ID, nil, true)
	_ = revResp.Body.Close()
	if revResp.StatusCode != http.StatusOK {
		t.Fatalf("revoke expected 200, got %d", revResp.StatusCode)
	}

	resp4 := doReq(http.MethodPost, "/api/orgs/"+org.ID+"/seats", map[string]string{
		"email": "carol@contoso.example", "userName": "Carol",
	}, true)
	_ = resp4.Body.Close()
	if resp4.StatusCode != http.StatusCreated {
		t.Fatalf("expected freed seat assignment to return 201, got %d", resp4.StatusCode)
	}
}
