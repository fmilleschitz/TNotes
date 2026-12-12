package licenseportal

import (
	"crypto/ed25519"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/fmilleschitz/TNotes/internal/license"
)

//go:embed dashboard.html
var dashboardHTML []byte

// Server serves the Enterprise License Admin Dashboard and JSON API.
type Server struct {
	store      Store
	privKey    ed25519.PrivateKey
	pubKey     ed25519.PublicKey
	adminToken string
	mux        *http.ServeMux
}

// NewServer creates a configured HTTP handler for enterprise seat management and Ed25519 license issuance.
func NewServer(store Store, privKey ed25519.PrivateKey, adminToken string) (*Server, error) {
	if store == nil {
		return nil, errors.New("store is required")
	}
	if len(privKey) != ed25519.PrivateKeySize {
		return nil, errors.New("valid 64-byte Ed25519 private key is required")
	}
	pub := privKey.Public().(ed25519.PublicKey)

	s := &Server{
		store:      store,
		privKey:    privKey,
		pubKey:     pub,
		adminToken: strings.TrimSpace(adminToken),
		mux:        http.NewServeMux(),
	}
	s.registerRoutes()
	return s, nil
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /", s.handleDashboard)
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /api/public-key", s.requireAdmin(s.handlePublicKey))
	s.mux.HandleFunc("GET /api/orgs", s.requireAdmin(s.handleListOrgs))
	s.mux.HandleFunc("POST /api/orgs", s.requireAdmin(s.handleCreateOrg))
	s.mux.HandleFunc("GET /api/orgs/{id}/seats", s.requireAdmin(s.handleListSeats))
	s.mux.HandleFunc("POST /api/orgs/{id}/seats", s.requireAdmin(s.handleAssignSeat))
	s.mux.HandleFunc("DELETE /api/orgs/{id}/seats/{seatId}", s.requireAdmin(s.handleRevokeSeat))
	s.mux.HandleFunc("GET /api/orgs/{id}/license", s.requireAdmin(s.handleDownloadOrgLicense))
	s.mux.HandleFunc("GET /api/orgs/{id}/seats/{seatId}/license", s.requireAdmin(s.handleDownloadSeatLicense))
}

func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.adminToken != "" {
			auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if subtle.ConstantTimeCompare([]byte(auth), []byte(s.adminToken)) != 1 {
				http.Error(w, "unauthorized: missing or invalid admin bearer token", http.StatusUnauthorized)
				return
			}
		}
		next(w, r)
	}
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(dashboardHTML)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handlePublicKey(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"publicKey": license.EncodePublicKey(s.pubKey),
	})
}

func (s *Server) handleListOrgs(w http.ResponseWriter, r *http.Request) {
	orgs, err := s.store.ListOrgs(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, orgs)
}

func (s *Server) handleCreateOrg(w http.ResponseWriter, r *http.Request) {
	var req Organization
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}
	// Always server-generate organization IDs; ignore caller-supplied IDs (SEC-05).
	req.ID = ""
	created, err := s.store.CreateOrg(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleListSeats(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("id")
	seats, err := s.store.ListSeats(r.Context(), orgID)
	if errors.Is(err, ErrNotFound) {
		http.Error(w, "organization not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, seats)
}

func (s *Server) handleAssignSeat(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("id")
	var req struct {
		Email    string `json:"email"`
		UserName string `json:"userName"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}

	seat, err := s.store.AssignSeat(r.Context(), orgID, req.Email, req.UserName)
	if errors.Is(err, ErrNotFound) {
		http.Error(w, "organization not found", http.StatusNotFound)
		return
	}
	if errors.Is(err, ErrSeatLimitReached) || errors.Is(err, ErrDuplicateSeat) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, seat)
}

func (s *Server) handleRevokeSeat(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("id")
	seatID := r.PathValue("seatId")
	err := s.store.RevokeSeat(r.Context(), orgID, seatID)
	if errors.Is(err, ErrNotFound) {
		http.Error(w, "active seat not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}

func (s *Server) handleDownloadOrgLicense(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("id")
	org, err := s.store.GetOrg(r.Context(), orgID)
	if errors.Is(err, ErrNotFound) {
		http.Error(w, "organization not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	signed, err := license.Sign(s.privKey, license.License{
		ID:           org.ID,
		Organization: org.Name,
		Seats:        org.MaxSeats,
		Features:     org.Features,
		IssuedAt:     time.Now().UTC(),
		ExpiresAt:    org.ExpiresAt.UTC(),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.tnotes-license"`, sanitizeDownloadName(org.ID)))
	_, _ = w.Write(signed)
}

func (s *Server) handleDownloadSeatLicense(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("id")
	seatID := r.PathValue("seatId")

	org, err := s.store.GetOrg(r.Context(), orgID)
	if errors.Is(err, ErrNotFound) {
		http.Error(w, "organization not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	seat, err := s.store.GetSeat(r.Context(), orgID, seatID)
	if errors.Is(err, ErrNotFound) || !seat.Active {
		http.Error(w, "active seat not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	signed, err := license.Sign(s.privKey, license.License{
		ID:           seat.ID,
		Organization: org.Name,
		SeatEmail:    seat.Email,
		Seats:        org.MaxSeats,
		Features:     org.Features,
		IssuedAt:     time.Now().UTC(),
		ExpiresAt:    org.ExpiresAt.UTC(),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.tnotes-license"`, sanitizeDownloadName(seat.ID)))
	_, _ = w.Write(signed)
}

func sanitizeDownloadName(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "license"
	}
	return b.String()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
