// Package licenseportal implements TNotes's Enterprise License Admin Dashboard and
// REST API backed by PostgreSQL (pure-Go pgx/v5) for seat allocation and offline Ed25519 signing.
package licenseportal

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

var (
	ErrNotFound         = errors.New("record not found")
	ErrSeatLimitReached = errors.New("organization seat quota reached")
	ErrDuplicateSeat    = errors.New("seat email is already active in this organization")
)

// Organization represents an enterprise customer with a seat quota, feature flags, and expiry date.
type Organization struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Domain    string    `json:"domain,omitempty"`
	MaxSeats  int       `json:"maxSeats"`
	Features  []string  `json:"features"`
	ExpiresAt time.Time `json:"expiresAt"`
	CreatedAt time.Time `json:"createdAt"`
}

// OrganizationSummary enriches Organization with live seat utilization counts.
type OrganizationSummary struct {
	Organization
	UsedSeats      int `json:"usedSeats"`
	AvailableSeats int `json:"availableSeats"`
}

// Seat represents an individual user seat assigned under an Organization.
type Seat struct {
	ID         string     `json:"id"`
	OrgID      string     `json:"orgId"`
	Email      string     `json:"email"`
	UserName   string     `json:"userName"`
	Active     bool       `json:"active"`
	AssignedAt time.Time  `json:"assignedAt"`
	RevokedAt  *time.Time `json:"revokedAt,omitempty"`
}

// Store abstracts persistence (PostgreSQL in production, MemoryStore in unit tests / demo mode).
type Store interface {
	Migrate(ctx context.Context) error
	CreateOrg(ctx context.Context, org Organization) (Organization, error)
	ListOrgs(ctx context.Context) ([]OrganizationSummary, error)
	GetOrg(ctx context.Context, id string) (Organization, error)
	AssignSeat(ctx context.Context, orgID string, email string, userName string) (Seat, error)
	ListSeats(ctx context.Context, orgID string) ([]Seat, error)
	GetSeat(ctx context.Context, orgID string, seatID string) (Seat, error)
	RevokeSeat(ctx context.Context, orgID string, seatID string) error
	Close() error
}

func newID(prefix string) string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
	}
	return prefix + "-" + hex.EncodeToString(buf[:])
}

func cleanFeatures(in []string) []string {
	out := make([]string, 0, len(in))
	for _, f := range in {
		c := strings.ToLower(strings.TrimSpace(f))
		if c != "" && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	slices.Sort(out)
	return out
}
