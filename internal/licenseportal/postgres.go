package licenseportal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // Pure-Go PostgreSQL driver (no CGO).
)

// PostgresStore persists enterprise organizations and seat assignments in PostgreSQL.
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore connects to PostgreSQL using dsn (e.g. postgres://user:pass@localhost:5432/tnotes_licenses?sslmode=disable).
func NewPostgresStore(ctx context.Context, dsn string) (*PostgresStore, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("PostgreSQL DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres connection: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return &PostgresStore{db: db}, nil
}

// Close releases the PostgreSQL connection pool.
func (s *PostgresStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Migrate ensures the PostgreSQL schema for organizations and seats exists.
func (s *PostgresStore) Migrate(ctx context.Context) error {
	ddl := []string{
		`CREATE TABLE IF NOT EXISTS organizations (
			id           TEXT PRIMARY KEY,
			name         TEXT NOT NULL,
			domain       TEXT NOT NULL DEFAULT '',
			max_seats    INTEGER NOT NULL CHECK (max_seats >= 1),
			features_csv TEXT NOT NULL DEFAULT '',
			expires_at   TIMESTAMPTZ NOT NULL,
			created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS seats (
			id          TEXT PRIMARY KEY,
			org_id      TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
			email       TEXT NOT NULL,
			user_name   TEXT NOT NULL DEFAULT '',
			active      BOOLEAN NOT NULL DEFAULT TRUE,
			assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			revoked_at  TIMESTAMPTZ NULL
		);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_seats_org_active_email
			ON seats (org_id, LOWER(email))
			WHERE active = TRUE;`,
		`CREATE INDEX IF NOT EXISTS idx_seats_org_id ON seats (org_id);`,
	}

	for _, stmt := range ddl {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("postgres migrate: %w", err)
		}
	}
	return nil
}

// CreateOrg inserts a new enterprise organization.
func (s *PostgresStore) CreateOrg(ctx context.Context, org Organization) (Organization, error) {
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

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO organizations (id, name, domain, max_seats, features_csv, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, org.ID, org.Name, org.Domain, org.MaxSeats, strings.Join(org.Features, ","), org.ExpiresAt.UTC(), org.CreatedAt)
	if err != nil {
		return Organization{}, fmt.Errorf("insert organization: %w", err)
	}
	return org, nil
}

// ListOrgs returns all organizations along with active seat utilization.
func (s *PostgresStore) ListOrgs(ctx context.Context) ([]OrganizationSummary, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT o.id, o.name, o.domain, o.max_seats, o.features_csv, o.expires_at, o.created_at,
		       COUNT(st.id) FILTER (WHERE st.active = TRUE) AS used_seats
		FROM organizations o
		LEFT JOIN seats st ON st.org_id = o.id
		GROUP BY o.id
		ORDER BY o.created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]OrganizationSummary, 0)
	for rows.Next() {
		var (
			sum         OrganizationSummary
			featuresCSV string
		)
		if err := rows.Scan(
			&sum.ID, &sum.Name, &sum.Domain, &sum.MaxSeats,
			&featuresCSV, &sum.ExpiresAt, &sum.CreatedAt, &sum.UsedSeats,
		); err != nil {
			return nil, err
		}
		sum.Features = splitCSV(featuresCSV)
		sum.AvailableSeats = max(0, sum.MaxSeats-sum.UsedSeats)
		out = append(out, sum)
	}
	return out, rows.Err()
}

// GetOrg returns a single organization by ID.
func (s *PostgresStore) GetOrg(ctx context.Context, id string) (Organization, error) {
	var (
		org         Organization
		featuresCSV string
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, domain, max_seats, features_csv, expires_at, created_at
		FROM organizations WHERE id = $1
	`, id).Scan(&org.ID, &org.Name, &org.Domain, &org.MaxSeats, &featuresCSV, &org.ExpiresAt, &org.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Organization{}, ErrNotFound
	}
	if err != nil {
		return Organization{}, fmt.Errorf("get organization: %w", err)
	}
	org.Features = splitCSV(featuresCSV)
	return org, nil
}

// AssignSeat allocates a new active seat atomically, enforcing the organization's max_seats quota.
func (s *PostgresStore) AssignSeat(ctx context.Context, orgID string, email string, userName string) (Seat, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	userName = strings.TrimSpace(userName)
	if email == "" || !strings.Contains(email, "@") {
		return Seat{}, errors.New("valid seat email is required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Seat{}, fmt.Errorf("begin assign seat tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var maxSeats int
	if err := tx.QueryRowContext(ctx, `SELECT max_seats FROM organizations WHERE id = $1 FOR UPDATE`, orgID).Scan(&maxSeats); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Seat{}, ErrNotFound
		}
		return Seat{}, fmt.Errorf("lock organization: %w", err)
	}

	var duplicateCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM seats WHERE org_id = $1 AND active = TRUE AND LOWER(email) = $2`, orgID, email).Scan(&duplicateCount); err != nil {
		return Seat{}, err
	}
	if duplicateCount > 0 {
		return Seat{}, ErrDuplicateSeat
	}

	var usedSeats int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM seats WHERE org_id = $1 AND active = TRUE`, orgID).Scan(&usedSeats); err != nil {
		return Seat{}, err
	}
	if usedSeats >= maxSeats {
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
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO seats (id, org_id, email, user_name, active, assigned_at)
		VALUES ($1, $2, $3, $4, TRUE, $5)
	`, seat.ID, seat.OrgID, seat.Email, seat.UserName, seat.AssignedAt); err != nil {
		return Seat{}, fmt.Errorf("insert seat: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return Seat{}, fmt.Errorf("commit seat assignment: %w", err)
	}
	return seat, nil
}

// ListSeats returns all seats (active first, then revoked) for orgID.
func (s *PostgresStore) ListSeats(ctx context.Context, orgID string) ([]Seat, error) {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT 1 FROM organizations WHERE id = $1`, orgID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("verify organization: %w", err)
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, org_id, email, user_name, active, assigned_at, revoked_at
		FROM seats
		WHERE org_id = $1
		ORDER BY active DESC, assigned_at DESC
	`, orgID)
	if err != nil {
		return nil, fmt.Errorf("list seats: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]Seat, 0)
	for rows.Next() {
		var (
			st      Seat
			revoked sql.NullTime
		)
		if err := rows.Scan(&st.ID, &st.OrgID, &st.Email, &st.UserName, &st.Active, &st.AssignedAt, &revoked); err != nil {
			return nil, err
		}
		if revoked.Valid {
			t := revoked.Time
			st.RevokedAt = &t
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// GetSeat returns a specific seat belonging to orgID.
func (s *PostgresStore) GetSeat(ctx context.Context, orgID string, seatID string) (Seat, error) {
	var (
		st      Seat
		revoked sql.NullTime
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT id, org_id, email, user_name, active, assigned_at, revoked_at
		FROM seats
		WHERE org_id = $1 AND id = $2
	`, orgID, seatID).Scan(&st.ID, &st.OrgID, &st.Email, &st.UserName, &st.Active, &st.AssignedAt, &revoked)
	if errors.Is(err, sql.ErrNoRows) {
		return Seat{}, ErrNotFound
	}
	if err != nil {
		return Seat{}, fmt.Errorf("get seat: %w", err)
	}
	if revoked.Valid {
		t := revoked.Time
		st.RevokedAt = &t
	}
	return st, nil
}

// RevokeSeat marks a seat inactive, freeing its slot in the organization's quota.
func (s *PostgresStore) RevokeSeat(ctx context.Context, orgID string, seatID string) error {
	res, err := s.db.ExecContext(ctx, `
		UPDATE seats SET active = FALSE, revoked_at = NOW()
		WHERE org_id = $1 AND id = $2 AND active = TRUE
	`, orgID, seatID)
	if err != nil {
		return fmt.Errorf("revoke seat: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func splitCSV(csv string) []string {
	if strings.TrimSpace(csv) == "" {
		return []string{}
	}
	parts := strings.Split(csv, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
