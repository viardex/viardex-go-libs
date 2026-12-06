// Package pgconv converts between pgx/pgtype database values and native Go or shopspring/decimal types.
package pgconv

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"
)

func TextToPG(s string) pgtype.Text {
	return pgtype.Text{
		String: s,
		Valid:  s != "",
	}
}

func PGToText(t pgtype.Text) string {
	if t.Valid {
		return t.String
	}
	return ""
}

func PGToTextPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	v := t.String
	return &v
}

func PGToNonEmptyTextPtr(t pgtype.Text) *string {
	if !t.Valid || t.String == "" {
		return nil
	}
	v := t.String
	return &v
}

func TextPtrToPG(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func BoolPtrToPG(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *b, Valid: true}
}

func UUIDToPG(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{
		Bytes: u,
		Valid: true,
	}
}

func ParseOptionalUUIDToPG(id string) pgtype.UUID {
	u, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: u, Valid: true}
}

func PGToUUID(u pgtype.UUID) string {
	if u.Valid {
		return uuid.UUID(u.Bytes).String()
	}
	return ""
}

func NumericToString(n pgtype.Numeric) string {
	if !n.Valid || n.NaN || n.InfinityModifier != pgtype.Finite || n.Int == nil {
		return "0.00"
	}
	f := new(big.Float).SetInt(n.Int)
	if n.Exp < 0 {
		div := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-n.Exp)), nil))
		f.Quo(f, div)
	} else if n.Exp > 0 {
		mul := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n.Exp)), nil))
		f.Mul(f, mul)
	}
	return fmt.Sprintf("%.2f", f)
}

func DecimalToNumeric(d decimal.Decimal) pgtype.Numeric {
	n := pgtype.Numeric{Valid: true}
	_ = n.Scan(d.StringFixed(2))
	return n
}

func DecimalToNumericPrecise(d decimal.Decimal, scale int32) pgtype.Numeric {
	n := pgtype.Numeric{Valid: true}
	_ = n.Scan(d.StringFixed(scale))
	return n
}

func NumericToDecimal(n pgtype.Numeric) decimal.Decimal {
	if !n.Valid || n.NaN || n.Int == nil {
		return decimal.Zero
	}
	return decimal.NewFromBigInt(new(big.Int).Set(n.Int), n.Exp)
}

func AddBalance(current pgtype.Numeric, amount decimal.Decimal) pgtype.Numeric {
	curr := NumericToDecimal(current)
	return DecimalToNumeric(curr.Add(amount))
}

func SubBalance(current pgtype.Numeric, amount decimal.Decimal) pgtype.Numeric {
	curr := NumericToDecimal(current)
	return DecimalToNumeric(curr.Sub(amount))
}

func FloatToNumeric(f float64) pgtype.Numeric {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return pgtype.Numeric{Valid: false}
	}
	if f == 0 {
		f = 0
	}
	d := decimal.NewFromFloat(f).Round(2)
	n := pgtype.Numeric{Valid: true}
	_ = n.Scan(d.StringFixed(2))
	return n
}

// FloatToNonNegativeNumeric converts a finite non-negative float64 to a 2dp pgtype.Numeric.
func FloatToNonNegativeNumeric(f float64) (pgtype.Numeric, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return pgtype.Numeric{}, errors.New("amount must be a finite number")
	}
	if f < 0 {
		return pgtype.Numeric{}, errors.New("amount cannot be negative")
	}
	return FloatToNumeric(f), nil
}

func NumericToFloat(n pgtype.Numeric) float64 {
	d := NumericToDecimal(n)
	f, _ := d.Float64()
	return f
}

func PGNumericFloatPtr(n pgtype.Numeric) *float64 {
	if !n.Valid {
		return nil
	}
	v := NumericToFloat(n)
	return &v
}

func DateToPG(t time.Time) pgtype.Date {
	return pgtype.Date{
		Time:  t,
		Valid: !t.IsZero(),
	}
}

func TimestampToPG(t time.Time) pgtype.Timestamp {
	return pgtype.Timestamp{
		Time:  t,
		Valid: !t.IsZero(),
	}
}

func TimestamptzToPG(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{
		Time:  t,
		Valid: !t.IsZero(),
	}
}

func TimestamptzPtrToPG(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
