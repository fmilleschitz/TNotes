// Package license performs 100% offline Ed25519 signature verification of enterprise
// license files using an embedded public key. No network phone-home is ever performed.
package license

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	LicenseVersion = 1

	ModeCommunity  = "community"
	ModeEnterprise = "enterprise"
	ModeExpired    = "expired"
	ModeInvalid    = "invalid"

	FeatureTeamWorkspaces  = "team-workspaces"
	FeatureReviewWorkflows = "review-workflows"
	FeaturePDFExport       = "pdf-export"
	FeatureEnterpriseAdmin = "enterprise-admin"
	FeaturePrioritySupport = "priority-support"
)

var (
	ErrInvalidFormat    = errors.New("invalid license file format")
	ErrInvalidSignature = errors.New("license Ed25519 signature verification failed")
	ErrExpired          = errors.New("license has expired")
	ErrInvalidPublicKey = errors.New("invalid Ed25519 public key")
)

// DefaultPublicKeyBase64 is the embedded Ed25519 public key used for offline verification.
// Production release builds should inject their release public key via:
// -ldflags "-X github.com/fmilleschitz/TNotes/internal/license.DefaultPublicKeyBase64=<base64>"
var DefaultPublicKeyBase64 = "oB6R7wG1t9L7r8pC2kL4m6N8qR0sT2uV4wX6yZ8aB0c="

// License describes the signed payload inside an offline enterprise license file.
type License struct {
	ID           string    `json:"id"`
	Organization string    `json:"organization"`
	SeatEmail    string    `json:"seatEmail,omitempty"`
	Seats        int       `json:"seats"`
	Features     []string  `json:"features"`
	IssuedAt     time.Time `json:"issuedAt"`
	ExpiresAt    time.Time `json:"expiresAt"`
}

// HasFeature reports whether the license grants the named feature flag.
func (l *License) HasFeature(flag string) bool {
	if l == nil {
		return false
	}
	target := strings.ToLower(strings.TrimSpace(flag))
	for _, f := range l.Features {
		if strings.ToLower(strings.TrimSpace(f)) == target || f == "*" {
			return true
		}
	}
	return false
}

// SignedEnvelope is the portable JSON wire format persisted in `.tnotes-license` files.
// Signing the raw base64-decoded payload bytes guarantees deterministic verification.
type SignedEnvelope struct {
	Version   int    `json:"version"`
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

// Status summarizes the local offline license state for the UI.
type Status struct {
	Valid         bool     `json:"valid"`
	Mode          string   `json:"mode"` // "community", "enterprise", "expired", "invalid"
	License       *License `json:"license,omitempty"`
	FilePath      string   `json:"filePath,omitempty"`
	Error         string   `json:"error,omitempty"`
	DaysRemaining int      `json:"daysRemaining"`
	Features      []string `json:"features"`
}

// Verifier validates signed license bytes completely offline.
type Verifier interface {
	Verify(raw []byte) (*License, error)
}

// Ed25519Verifier verifies SignedEnvelope license bytes offline using an Ed25519 public key.
type Ed25519Verifier struct {
	pub ed25519.PublicKey
	now func() time.Time
}

// NewVerifier creates an Ed25519Verifier from a raw 32-byte Ed25519 public key.
func NewVerifier(pub ed25519.PublicKey) (*Ed25519Verifier, error) {
	if len(pub) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("%w: expected %d bytes, got %d", ErrInvalidPublicKey, ed25519.PublicKeySize, len(pub))
	}
	copied := make(ed25519.PublicKey, ed25519.PublicKeySize)
	copy(copied, pub)
	return &Ed25519Verifier{
		pub: copied,
		now: time.Now,
	}, nil
}

// NewDefaultVerifier loads the Ed25519 public key from TNOTES_LICENSE_PUBLIC_KEY (if set)
// or falls back to the compiled-in DefaultPublicKeyBase64.
func NewDefaultVerifier() (*Ed25519Verifier, error) {
	b64 := strings.TrimSpace(os.Getenv("TNOTES_LICENSE_PUBLIC_KEY"))
	if b64 == "" {
		b64 = DefaultPublicKeyBase64
	}
	pub, err := DecodePublicKey(b64)
	if err != nil {
		return nil, err
	}
	return NewVerifier(pub)
}

// GenerateKeyPair creates a fresh Ed25519 key pair for signing and verifying license files.
func GenerateKeyPair() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	return ed25519.GenerateKey(rand.Reader)
}

// EncodePublicKey encodes an Ed25519 public key as standard Base64.
func EncodePublicKey(pub ed25519.PublicKey) string {
	return base64.StdEncoding.EncodeToString(pub)
}

// DecodePublicKey decodes a standard Base64 Ed25519 public key.
func DecodePublicKey(encoded string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPublicKey, err)
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("%w: expected %d bytes, got %d", ErrInvalidPublicKey, ed25519.PublicKeySize, len(raw))
	}
	return ed25519.PublicKey(raw), nil
}

// EncodePrivateKey encodes an Ed25519 private key as standard Base64.
func EncodePrivateKey(priv ed25519.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(priv)
}

// DecodePrivateKey decodes a standard Base64 Ed25519 private key (64-byte key or 32-byte seed).
func DecodePrivateKey(encoded string) (ed25519.PrivateKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return nil, fmt.Errorf("decode private key: %w", err)
	}
	switch len(raw) {
	case ed25519.PrivateKeySize:
		return ed25519.PrivateKey(raw), nil
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(raw), nil
	default:
		return nil, fmt.Errorf("invalid Ed25519 private key length %d (expected 32 or 64 bytes)", len(raw))
	}
}

// Sign produces a pretty-printed SignedEnvelope JSON document signed with priv.
func Sign(priv ed25519.PrivateKey, lic License) ([]byte, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid Ed25519 private key")
	}
	lic.ID = strings.TrimSpace(lic.ID)
	lic.Organization = strings.TrimSpace(lic.Organization)
	lic.SeatEmail = strings.TrimSpace(lic.SeatEmail)
	if lic.ID == "" {
		return nil, errors.New("license ID is required")
	}
	if lic.Organization == "" {
		return nil, errors.New("organization is required")
	}
	if lic.Seats < 1 {
		return nil, errors.New("seats must be at least 1")
	}
	if lic.IssuedAt.IsZero() {
		lic.IssuedAt = time.Now().UTC()
	}
	if lic.ExpiresAt.IsZero() {
		return nil, errors.New("license expiry timestamp is required")
	}
	lic.Features = normalizeFeatures(lic.Features)

	payloadBytes, err := json.Marshal(lic)
	if err != nil {
		return nil, fmt.Errorf("marshal license payload: %w", err)
	}
	sig := ed25519.Sign(priv, payloadBytes)

	env := SignedEnvelope{
		Version:   LicenseVersion,
		Payload:   base64.StdEncoding.EncodeToString(payloadBytes),
		Signature: base64.StdEncoding.EncodeToString(sig),
	}
	out, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal signed envelope: %w", err)
	}
	return append(out, '\n'), nil
}

// Verify checks the Ed25519 signature, payload integrity, and expiration completely offline.
func (v *Ed25519Verifier) Verify(raw []byte) (*License, error) {
	var env SignedEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidFormat, err)
	}
	if env.Version != LicenseVersion || env.Payload == "" || env.Signature == "" {
		return nil, ErrInvalidFormat
	}

	payloadBytes, err := base64.StdEncoding.DecodeString(env.Payload)
	if err != nil {
		return nil, fmt.Errorf("%w: decode payload", ErrInvalidFormat)
	}
	sigBytes, err := base64.StdEncoding.DecodeString(env.Signature)
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		return nil, ErrInvalidSignature
	}

	if !ed25519.Verify(v.pub, payloadBytes, sigBytes) {
		return nil, ErrInvalidSignature
	}

	var lic License
	if err := json.Unmarshal(payloadBytes, &lic); err != nil {
		return nil, fmt.Errorf("%w: unmarshal payload", ErrInvalidFormat)
	}
	if lic.ID == "" || lic.Organization == "" || lic.Seats < 1 {
		return nil, fmt.Errorf("%w: missing required fields", ErrInvalidFormat)
	}
	lic.Features = normalizeFeatures(lic.Features)

	now := v.now().UTC()
	if !lic.ExpiresAt.IsZero() && now.After(lic.ExpiresAt) {
		return &lic, fmt.Errorf("%w (expired %s)", ErrExpired, lic.ExpiresAt.Format("2006-01-02"))
	}

	return &lic, nil
}

// Store persists and verifies the user's active local `.tnotes-license` file offline.
type Store struct {
	filePath string
	verifier *Ed25519Verifier
}

// NewStore creates a local license store reading/writing filePath.
func NewStore(filePath string, verifier *Ed25519Verifier) *Store {
	return &Store{
		filePath: filePath,
		verifier: verifier,
	}
}

// Status evaluates the currently installed license file completely offline.
func (s *Store) Status() Status {
	if s == nil || s.filePath == "" {
		return Status{Mode: ModeCommunity, Features: []string{}}
	}
	raw, err := os.ReadFile(s.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Status{Mode: ModeCommunity, Features: []string{}}
		}
		return Status{Mode: ModeInvalid, FilePath: s.filePath, Error: err.Error(), Features: []string{}}
	}
	return s.evaluateBytes(raw)
}

// Install validates signed license bytes offline and persists them if cryptographically valid.
func (s *Store) Install(raw []byte) (Status, error) {
	if s == nil || s.verifier == nil {
		return Status{Mode: ModeInvalid, Features: []string{}}, errors.New("license verifier not configured")
	}
	st := s.evaluateBytes(raw)
	if !st.Valid {
		return st, errors.New(st.Error)
	}
	if s.filePath != "" {
		if err := os.MkdirAll(filepath.Dir(s.filePath), 0o700); err != nil {
			return st, fmt.Errorf("create license directory: %w", err)
		}
		if err := os.WriteFile(s.filePath, raw, 0o600); err != nil {
			return st, fmt.Errorf("save license file: %w", err)
		}
		st.FilePath = s.filePath
	}
	return st, nil
}

// Remove deletes the locally installed license file and reverts to Community mode.
func (s *Store) Remove() (Status, error) {
	if s != nil && s.filePath != "" {
		if err := os.Remove(s.filePath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return s.Status(), fmt.Errorf("remove license file: %w", err)
		}
	}
	return Status{Mode: ModeCommunity, Features: []string{}}, nil
}

func (s *Store) evaluateBytes(raw []byte) Status {
	if s.verifier == nil {
		return Status{Mode: ModeInvalid, FilePath: s.filePath, Error: "verifier unavailable", Features: []string{}}
	}
	lic, err := s.verifier.Verify(raw)
	if err != nil {
		mode := ModeInvalid
		if errors.Is(err, ErrExpired) {
			mode = ModeExpired
		}
		var feats []string
		if lic != nil {
			feats = lic.Features
		}
		if feats == nil {
			feats = []string{}
		}
		return Status{
			Valid:    false,
			Mode:     mode,
			License:  lic,
			FilePath: s.filePath,
			Error:    err.Error(),
			Features: feats,
		}
	}

	now := s.verifier.now().UTC()
	remaining := int(math.Ceil(lic.ExpiresAt.Sub(now).Hours() / 24))
	if remaining < 0 {
		remaining = 0
	}
	return Status{
		Valid:         true,
		Mode:          ModeEnterprise,
		License:       lic,
		FilePath:      s.filePath,
		DaysRemaining: remaining,
		Features:      lic.Features,
	}
}

func normalizeFeatures(in []string) []string {
	out := make([]string, 0, len(in))
	for _, f := range in {
		cleaned := strings.ToLower(strings.TrimSpace(f))
		if cleaned != "" && !slices.Contains(out, cleaned) {
			out = append(out, cleaned)
		}
	}
	slices.Sort(out)
	return out
}
