// Package license performs offline Ed25519 signature verification of enterprise license
// files using an embedded public key. Implemented in Milestone 4.
package license

import "time"

// License describes a signed offline enterprise license payload.
type License struct {
	ID           string    `json:"id"`
	Organization string    `json:"organization"`
	Seats        int       `json:"seats"`
	Features     []string  `json:"features"`
	IssuedAt     time.Time `json:"issuedAt"`
	ExpiresAt    time.Time `json:"expiresAt"`
}

// Verifier validates signed license bytes completely offline.
type Verifier interface {
	Verify(raw []byte) (*License, error)
}
