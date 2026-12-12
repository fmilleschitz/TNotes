package license

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestEd25519SignVerifyAndTamperRejection(t *testing.T) {
	pub, priv, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	verifier, err := NewVerifier(pub)
	if err != nil {
		t.Fatalf("NewVerifier failed: %v", err)
	}
	verifier.now = func() time.Time { return now }

	lic := License{
		ID:           "lic-acme-001",
		Organization: "Acme Engineering GmbH",
		SeatEmail:    "dev@acme.example",
		Seats:        25,
		Features:     []string{FeaturePDFExport, FeatureTeamWorkspaces, FeatureReviewWorkflows},
		IssuedAt:     now,
		ExpiresAt:    now.AddDate(1, 0, 0),
	}

	signed, err := Sign(priv, lic)
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	verified, err := verifier.Verify(signed)
	if err != nil {
		t.Fatalf("Verify valid license failed: %v", err)
	}
	if verified.Organization != lic.Organization || verified.Seats != 25 || !verified.HasFeature(FeatureTeamWorkspaces) {
		t.Fatalf("unexpected verified license: %+v", verified)
	}
	if verified.HasFeature("nonexistent-feature") {
		t.Fatal("expected nonexistent feature to return false")
	}

	// Tamper with payload seats count (e.g. 25 -> 999) without re-signing -> must reject!
	var env SignedEnvelope
	if err := json.Unmarshal(signed, &env); err != nil {
		t.Fatal(err)
	}
	rawPayload, _ := base64.StdEncoding.DecodeString(env.Payload)
	var tampered License
	_ = json.Unmarshal(rawPayload, &tampered)
	tampered.Seats = 999
	tamperedBytes, _ := json.Marshal(tampered)
	env.Payload = base64.StdEncoding.EncodeToString(tamperedBytes)
	tamperedDoc, _ := json.Marshal(env)

	if _, err := verifier.Verify(tamperedDoc); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature on tampered payload, got %v", err)
	}

	// Wrong public key -> must reject!
	otherPub, _, _ := GenerateKeyPair()
	otherVerifier, _ := NewVerifier(otherPub)
	if _, err := otherVerifier.Verify(signed); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature for wrong public key, got %v", err)
	}

	// Expired license -> must return ErrExpired!
	verifier.now = func() time.Time { return now.AddDate(2, 0, 0) }
	if _, err := verifier.Verify(signed); !errors.Is(err, ErrExpired) {
		t.Fatalf("expected ErrExpired for expired license, got %v", err)
	}
}

func TestLicenseStore_OfflineLifecycle(t *testing.T) {
	pub, priv, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := NewVerifier(pub)
	if err != nil {
		t.Fatal(err)
	}

	storePath := filepath.Join(t.TempDir(), "license.tnotes-license")
	store := NewStore(storePath, verifier)

	// No file -> community mode
	if st := store.Status(); st.Mode != ModeCommunity || st.Valid {
		t.Fatalf("expected community mode initially, got %+v", st)
	}

	signed, err := Sign(priv, License{
		ID:           "lic-002",
		Organization: "Beta Corp",
		Seats:        10,
		Features:     []string{FeatureEnterpriseAdmin},
		IssuedAt:     time.Now().UTC(),
		ExpiresAt:    time.Now().UTC().Add(30 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	installed, err := store.Install(signed)
	if err != nil || !installed.Valid || installed.Mode != ModeEnterprise {
		t.Fatalf("Install failed: err=%v status=%+v", err, installed)
	}

	// Reload from disk offline
	reloaded := store.Status()
	if !reloaded.Valid || reloaded.License.Organization != "Beta Corp" || reloaded.DaysRemaining < 29 {
		t.Fatalf("unexpected reloaded status: %+v", reloaded)
	}

	// Remove reverts to community
	removed, err := store.Remove()
	if err != nil || removed.Mode != ModeCommunity {
		t.Fatalf("Remove failed: err=%v status=%+v", err, removed)
	}
}
