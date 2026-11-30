package idgen

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"
)

const base62Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

var (
	refMu         sync.Mutex
	lastNumericID uint64
)

type ReferenceOptions struct {
	IncludeDate bool
	Date        time.Time
	Delimiter   string
}

type ReferenceOption func(*ReferenceOptions)

func WithDate(include bool) ReferenceOption {
	return func(o *ReferenceOptions) {
		o.IncludeDate = include
	}
}

func WithCustomDate(t time.Time) ReferenceOption {
	return func(o *ReferenceOptions) {
		o.IncludeDate = true
		o.Date = t
	}
}

func WithDelimiter(delimiter string) ReferenceOption {
	return func(o *ReferenceOptions) {
		o.Delimiter = delimiter
	}
}

func randomBase62(length int) string {
	var b strings.Builder
	b.Grow(length)
	maxIdx := big.NewInt(int64(len(base62Alphabet)))
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			b.WriteByte(base62Alphabet[(time.Now().UnixNano()+int64(i))%int64(len(base62Alphabet))])
			continue
		}
		b.WriteByte(base62Alphabet[n.Int64()])
	}
	return b.String()
}

func nextNumericID() uint64 {
	var rbuf [3]byte
	_, _ = rand.Read(rbuf[:])
	rand20 := uint64(rbuf[0])<<12 | uint64(rbuf[1])<<4 | uint64(rbuf[2]>>4)
	candidate := (uint64(time.Now().UnixMilli()) << 20) | rand20

	refMu.Lock()
	if candidate <= lastNumericID {
		candidate = lastNumericID + 1
	}
	lastNumericID = candidate
	refMu.Unlock()
	return candidate
}

// GenerateReference produces a sortable, pipe-delimited TakeNTrade/Moniepoint-style
// reference (e.g. "TRF|VX7kLm3aQ|1883164501234567890").
func GenerateReference(prefix string, opts ...ReferenceOption) string {
	cleanPrefix := strings.ToUpper(strings.TrimSpace(prefix))
	if cleanPrefix == "" {
		cleanPrefix = "TXN"
	}
	cfg := ReferenceOptions{
		IncludeDate: false,
		Delimiter:   "|",
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	delim := cfg.Delimiter
	if delim == "" {
		delim = "|"
	}
	randSeg := "VX" + randomBase62(7)
	numSeg := fmt.Sprintf("%d", nextNumericID())
	if cfg.IncludeDate {
		datePart := cfg.Date
		if datePart.IsZero() {
			datePart = time.Now().UTC()
		}
		return cleanPrefix + delim + datePart.Format("20060102") + delim + randSeg + delim + numSeg
	}
	return cleanPrefix + delim + randSeg + delim + numSeg
}

// GenerateIdempotentReference produces a deterministic pipe-delimited reference
// scoped by domain and key (e.g. "ATP|VX4mN8pQr|4829103847561920", 30 chars for 3-char prefix).
func GenerateIdempotentReference(prefix, scope, key string) string {
	if strings.TrimSpace(prefix) == "" || strings.TrimSpace(scope) == "" || strings.TrimSpace(key) == "" {
		return ""
	}
	identity := strings.ToLower(strings.TrimSpace(scope)) + "\n" + strings.TrimSpace(key)
	digest := sha256.Sum256([]byte(identity))

	var randBuf [9]byte
	randBuf[0] = 'V'
	randBuf[1] = 'X'
	for i := 0; i < 7; i++ {
		randBuf[2+i] = base62Alphabet[int(digest[i])%len(base62Alphabet)]
	}
	numVal := binary.BigEndian.Uint64(digest[8:16]) % 10_000_000_000_000_000
	numSeg := fmt.Sprintf("%016d", numVal)
	return strings.ToUpper(strings.TrimSpace(prefix)) + "|" + string(randBuf[:]) + "|" + numSeg
}
