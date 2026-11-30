// Package idgen generates monotonic ULIDs, UUIDv7 identifiers, and prefixed domain references.
package idgen

import (
	"crypto/rand"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/oklog/ulid/v2"
)

type ulidGenerator struct {
	mu      sync.Mutex
	entropy *ulid.MonotonicEntropy
}

func newULIDGenerator() *ulidGenerator {
	return &ulidGenerator{
		entropy: ulid.Monotonic(rand.Reader, 0),
	}
}

func (g *ulidGenerator) next() ulid.ULID {
	g.mu.Lock()
	defer g.mu.Unlock()
	id, err := ulid.New(ulid.Timestamp(time.Now().UTC()), g.entropy)
	if err != nil {
		return ulid.Make()
	}
	return id
}

var defaultULIDGen = newULIDGenerator()

// NewULID returns a lexicographically sortable 26-character Crockford Base32 ULID.
func NewULID() string {
	return defaultULIDGen.next().String()
}

// NewPrefixedULID returns a compact, sortable domain reference such as "SAV_01J...".
func NewPrefixedULID(prefix string) string {
	clean := strings.ToUpper(strings.TrimSpace(prefix))
	if clean == "" {
		clean = "TRX"
	}
	return clean + "_" + NewULID()
}

// NewULIDAsUUID packs a time-ordered 128-bit monotonic ULID into RFC 9562 UUIDv7 format.
func NewULIDAsUUID() uuid.UUID {
	u := uuid.UUID(defaultULIDGen.next())
	u[6] = (u[6] & 0x0f) | 0x70
	u[8] = (u[8] & 0x3f) | 0x80
	return u
}

func NewPGULID() pgtype.UUID {
	return pgtype.UUID{Bytes: NewULIDAsUUID(), Valid: true}
}

func ParseULID(raw string) (ulid.ULID, error) {
	return ulid.ParseStrict(strings.TrimSpace(raw))
}

func IsValidULID(raw string) bool {
	_, err := ParseULID(raw)
	return err == nil
}
