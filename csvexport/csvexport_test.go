package csvexport

import (
	"bytes"
	"encoding/csv"
	"testing"
)

func TestWrite_NeutralizesFormulaInjectionAndPreservesNegatives(t *testing.T) {
	type record struct {
		ID      string
		Formula string
		Amount  string
		Tab     string
	}

	items := []record{
		{ID: "1", Formula: "=CMD()", Amount: "-1250.50", Tab: "\tevil"},
		{ID: "2", Formula: "+SUM(1,2)", Amount: "-42", Tab: "\revil"},
		{ID: "3", Formula: "@HYPERLINK()", Amount: "-cmd()", Tab: `Quotes "and", commas`},
	}

	raw, err := Write([]string{"ID", "Formula", "Amount", "Note"}, items, func(r record) []string {
		return []string{r.ID, r.Formula, r.Amount, r.Tab}
	})
	if err != nil {
		t.Fatalf("Write error: %v", err)
	}

	parsed, err := csv.NewReader(bytes.NewReader(raw)).ReadAll()
	if err != nil {
		t.Fatalf("csv parse error: %v", err)
	}
	if len(parsed) != 4 {
		t.Fatalf("expected 4 rows, got %d", len(parsed))
	}

	if parsed[1][1] != "'=CMD()" || parsed[1][2] != "-1250.50" || parsed[1][3] != "'\tevil" {
		t.Fatalf("unexpected row 1: %#v", parsed[1])
	}
	if parsed[2][1] != "'+SUM(1,2)" || parsed[2][2] != "-42" || parsed[2][3] != "'\revil" {
		t.Fatalf("unexpected row 2: %#v", parsed[2])
	}
	if parsed[3][1] != "'@HYPERLINK()" || parsed[3][2] != "'-cmd()" || parsed[3][3] != `Quotes "and", commas` {
		t.Fatalf("unexpected row 3: %#v", parsed[3])
	}
}

func TestWrite_EmptyItemsWritesHeadersOnly(t *testing.T) {
	raw, err := Write([]string{"A", "B"}, []int(nil), func(v int) []string {
		return []string{""}
	})
	if err != nil {
		t.Fatalf("Write error: %v", err)
	}
	parsed, err := csv.NewReader(bytes.NewReader(raw)).ReadAll()
	if err != nil {
		t.Fatalf("csv parse error: %v", err)
	}
	if len(parsed) != 1 || parsed[0][0] != "A" || parsed[0][1] != "B" {
		t.Fatalf("expected header-only CSV, got %#v", parsed)
	}
}
