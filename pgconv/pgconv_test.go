package pgconv_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"
	"github.com/viardex/viardex-go-libs/pgconv"
)

func TestPGConv_Text(t *testing.T) {
	t.Parallel()
	pg := pgconv.TextToPG("hello")
	if !pg.Valid || pg.String != "hello" {
		t.Errorf("unexpected text: %+v", pg)
	}

	empty := pgconv.TextToPG("")
	if empty.Valid {
		t.Errorf("expected empty text to be invalid")
	}

	if pgconv.PGToText(pg) != "hello" {
		t.Errorf("expected 'hello', got '%s'", pgconv.PGToText(pg))
	}
	if pgconv.PGToText(empty) != "" {
		t.Errorf("expected empty string, got '%s'", pgconv.PGToText(empty))
	}
}

func TestPGConv_UUID(t *testing.T) {
	t.Parallel()
	id := uuid.New()
	pg := pgconv.UUIDToPG(id)
	if !pg.Valid || pg.Bytes != id {
		t.Errorf("unexpected pg uuid: %+v", pg)
	}

	str := pgconv.PGToUUID(pg)
	if str != id.String() {
		t.Errorf("expected %s, got %s", id.String(), str)
	}

	invalidPG := pgtype.UUID{Valid: false}
	if pgconv.PGToUUID(invalidPG) != "" {
		t.Errorf("expected empty string for invalid uuid")
	}
}

func TestPGConv_Numeric(t *testing.T) {
	t.Parallel()
	num := pgconv.FloatToNumeric(1250.75)
	if !num.Valid {
		t.Fatalf("expected valid numeric")
	}

	str := pgconv.NumericToString(num)
	if str != "1250.75" {
		t.Errorf("expected 1250.75, got %s", str)
	}

	f := pgconv.NumericToFloat(num)
	if f != 1250.75 {
		t.Errorf("expected 1250.75, got %f", f)
	}

	invalidNum := pgtype.Numeric{Valid: false}
	if pgconv.NumericToString(invalidNum) != "0.00" {
		t.Errorf("expected 0.00, got %s", pgconv.NumericToString(invalidNum))
	}
	if pgconv.NumericToFloat(invalidNum) != 0.0 {
		t.Errorf("expected 0.0, got %f", pgconv.NumericToFloat(invalidNum))
	}
}

func TestPGConv_DecimalArithmetic(t *testing.T) {
	t.Parallel()
	d := decimal.NewFromFloat(500.25)
	num := pgconv.DecimalToNumeric(d)
	if !num.Valid {
		t.Fatalf("expected valid numeric from decimal")
	}

	resD := pgconv.NumericToDecimal(num)
	if !resD.Equal(d) {
		t.Errorf("expected %s, got %s", d, resD)
	}

	addAmt := decimal.NewFromFloat(150.75)
	afterAdd := pgconv.AddBalance(num, addAmt)
	if pgconv.NumericToString(afterAdd) != "651.00" {
		t.Errorf("expected 651.00 after add, got %s", pgconv.NumericToString(afterAdd))
	}

	subAmt := decimal.NewFromFloat(100.25)
	afterSub := pgconv.SubBalance(num, subAmt)
	if pgconv.NumericToString(afterSub) != "400.00" {
		t.Errorf("expected 400.00 after sub, got %s", pgconv.NumericToString(afterSub))
	}
}

func TestPGConv_TimeAndDate(t *testing.T) {
	t.Parallel()
	now := time.Now().Truncate(24 * time.Hour)
	d := pgconv.DateToPG(now)
	if !d.Valid {
		t.Errorf("expected valid date")
	}

	ts := pgconv.TimestampToPG(now)
	if !ts.Valid {
		t.Errorf("expected valid timestamp")
	}

	zeroD := pgconv.DateToPG(time.Time{})
	if zeroD.Valid {
		t.Errorf("expected invalid date for zero time")
	}

	precise := decimal.RequireFromString("0.00045678")
	pgPrecise := pgconv.DecimalToNumericPrecise(precise, 8)
	if !pgconv.NumericToDecimal(pgPrecise).Equal(precise) {
		t.Errorf("expected precise %s, got %s", precise, pgconv.NumericToDecimal(pgPrecise))
	}
}

func TestPGConv_PointersAndExtendedHelpers(t *testing.T) {
	t.Parallel()
	if pgconv.PGToTextPtr(pgtype.Text{}) != nil {
		t.Fatalf("expected nil for invalid pgtype.Text")
	}
	validEmpty := pgtype.Text{String: "", Valid: true}
	if p := pgconv.PGToTextPtr(validEmpty); p == nil || *p != "" {
		t.Fatalf("expected empty string pointer for valid empty text, got %v", p)
	}
	if pgconv.PGToNonEmptyTextPtr(validEmpty) != nil {
		t.Fatalf("expected nil for empty text in PGToNonEmptyTextPtr")
	}
	if p := pgconv.PGToNonEmptyTextPtr(pgtype.Text{String: "abc", Valid: true}); p == nil || *p != "abc" {
		t.Fatalf("expected 'abc' pointer, got %v", p)
	}

	if tp := pgconv.TextPtrToPG(nil); tp.Valid {
		t.Fatalf("expected invalid pgtype.Text for nil pointer")
	}
	emptyStr := ""
	if tp := pgconv.TextPtrToPG(&emptyStr); !tp.Valid || tp.String != "" {
		t.Fatalf("expected valid empty text for non-nil empty pointer, got %+v", tp)
	}

	b := true
	if bp := pgconv.BoolPtrToPG(&b); !bp.Valid || !bp.Bool {
		t.Fatalf("expected valid true bool, got %+v", bp)
	}
	if bp := pgconv.BoolPtrToPG(nil); bp.Valid {
		t.Fatalf("expected invalid bool for nil")
	}

	id := uuid.New()
	if got := pgconv.ParseOptionalUUIDToPG(" " + id.String() + " "); !got.Valid || got.Bytes != id {
		t.Fatalf("expected parsed UUID %s, got %+v", id, got)
	}
	if got := pgconv.ParseOptionalUUIDToPG("bad-uuid"); got.Valid {
		t.Fatalf("expected invalid UUID for malformed input")
	}

	if pgconv.PGNumericFloatPtr(pgtype.Numeric{}) != nil {
		t.Fatalf("expected nil float ptr for invalid numeric")
	}
	if fp := pgconv.PGNumericFloatPtr(pgconv.FloatToNumeric(42.5)); fp == nil || *fp != 42.5 {
		t.Fatalf("expected 42.5 float ptr, got %v", fp)
	}

	now := time.Now().UTC()
	if tz := pgconv.TimestamptzToPG(now); !tz.Valid || !tz.Time.Equal(now) {
		t.Fatalf("expected valid timestamptz")
	}
	if tz := pgconv.TimestamptzPtrToPG(&now); !tz.Valid || !tz.Time.Equal(now) {
		t.Fatalf("expected valid timestamptz from ptr")
	}
	if tz := pgconv.TimestamptzPtrToPG(nil); tz.Valid {
		t.Fatalf("expected invalid timestamptz for nil ptr")
	}

	if !pgconv.IsUniqueViolation(&pgconn.PgError{Code: "23505"}) {
		t.Fatalf("expected true for 23505 pg error")
	}
	if pgconv.IsUniqueViolation(errors.New("other")) {
		t.Fatalf("expected false for non-unique error")
	}
}

func TestPGConv_NonFiniteAndNegativeGuards(t *testing.T) {
	t.Parallel()
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if got := pgconv.FloatToNumeric(bad); got.Valid {
			t.Fatalf("expected invalid numeric for %v, got %+v", bad, got)
		}
		if _, err := pgconv.FloatToNonNegativeNumeric(bad); err == nil {
			t.Fatalf("expected error from FloatToNonNegativeNumeric for %v", bad)
		}
	}
	if _, err := pgconv.FloatToNonNegativeNumeric(-0.01); err == nil {
		t.Fatalf("expected error for negative amount")
	}
	negZero := math.Copysign(0, -1)
	if got := pgconv.NumericToString(pgconv.FloatToNumeric(negZero)); got != "0.00" {
		t.Fatalf("expected 0.00 for -0.0, got %s", got)
	}
	nanNumeric := pgconv.FloatToNumeric(12.34)
	nanNumeric.NaN = true
	if got := pgconv.NumericToString(nanNumeric); got != "0.00" {
		t.Fatalf("expected 0.00 for NaN numeric, got %s", got)
	}
	infNumeric := pgconv.FloatToNumeric(12.34)
	infNumeric.InfinityModifier = pgtype.Infinity
	if got := pgconv.NumericToString(infNumeric); got != "0.00" {
		t.Fatalf("expected 0.00 for infinite numeric, got %s", got)
	}
}
