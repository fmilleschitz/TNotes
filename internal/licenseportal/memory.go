package licenseportal

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

// MemoryStore is an in-memory Store implementation for unit tests and local demo runs without PostgreSQL.
type MemoryStore struct {
	mu    sync.RWMutex
	orgs  map[string]Organization
	seats map[string][]Seat
}

// NewMemoryStore initializes a new thread-safe MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		orgs:  make(map[string]Organization),
		seats: make(map[string][]Seat),
	}
}

func (m *MemoryStore) Migrate(_ context.Context) error { return nil }
func (m *MemoryStore) Close() error                    { return nil }

func (m *MemoryStore) CreateOrg(_ context.Context, org Organization) (Organization, error) {
	org.Name = strings.TrimSpace(org.Name)
	org.Domain = strings.TrimSpace(org.Domain)
	if org.Name == "" {
		return Organization{}, errors.New("organization name is required")
	}
	if org.MaxSeats < 1 {
		return Organization{}, errors.New("maxSeats must be at least 1")
	}
	if org.ExpiresAt.IsZero() {
		org.ExpiresAt = time.Now().UTC().AddDate(1, 0, 0)
	}
	if org.ID == "" {
		org.ID = newID("org")
	}
	org.CreatedAt = time.Now().UTC()
	org.Features = cleanFeatures(org.Features)

	m.mu.Lock()
	defer m.mu.Unlock()
	m.orgs[org.ID] = org
	return org, nil
}

func (m *MemoryStore) ListOrgs(_ context.Context) ([]OrganizationSummary, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]OrganizationSummary, 0, len(m.orgs))
	for _, org := range m.orgs {
		used := 0
		for _, st := range m.seats[org.ID] {
			if st.Active {
				used++
			}
		}
		out = append(out, OrganizationSummary{
			Organization:   org,
			UsedSeats:      used,
			AvailableSeats: max(0, org.MaxSeats-used),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

func (m *MemoryStore) GetOrg(_ context.Context, id string) (Organization, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	org, ok := m.orgs[id]
	if !ok {
		return Organization{}, ErrNotFound
	}
	return org, nil
}

func (m *MemoryStore) AssignSeat(_ context.Context, orgID string, email string, userName string) (Seat, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	userName = strings.TrimSpace(userName)
	if email == "" || !strings.Contains(email, "@") {
		return Seat{}, errors.New("valid seat email is required")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	org, ok := m.orgs[orgID]
	if !ok {
		return Seat{}, ErrNotFound
	}

	used := 0
	for _, existing := range m.seats[orgID] {
		if existing.Active {
			used++
			if strings.EqualFold(existing.Email, email) {
				return Seat{}, ErrDuplicateSeat
			}
		}
	}
	if used >= org.MaxSeats {
		return Seat{}, ErrSeatLimitReached
	}

	seat := Seat{
		ID:         newID("seat"),
		OrgID:      orgID,
		Email:      email,
		UserName:   userName,
		Active:     true,
		AssignedAt: time.Now().UTC(),
	}
	m.seats[orgID] = append(m.seats[orgID], seat)
	return seat, nil
}

func (m *MemoryStore) ListSeats(_ context.Context, orgID string) ([]Seat, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if _, ok := m.orgs[orgID]; !ok {
		return nil, ErrNotFound
	}
	src := m.seats[orgID]
	out := make([]Seat, len(src))
	copy(out, src)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Active != out[j].Active {
			return out[i].Active
		}
		return out[i].AssignedAt.After(out[j].AssignedAt)
	})
	return out, nil
}

func (m *MemoryStore) GetSeat(_ context.Context, orgID string, seatID string) (Seat, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, st := range m.seats[orgID] {
		if st.ID == seatID {
			return st, nil
		}
	}
	return Seat{}, ErrNotFound
}

func (m *MemoryStore) RevokeSeat(_ context.Context, orgID string, seatID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := m.seats[orgID]
	for i := range list {
		if list[i].ID == seatID && list[i].Active {
			now := time.Now().UTC()
			list[i].Active = false
			list[i].RevokedAt = &now
			m.seats[orgID] = list
			return nil
		}
	}
	return ErrNotFound
}
