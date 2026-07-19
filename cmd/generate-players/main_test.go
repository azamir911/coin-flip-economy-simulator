package main

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
)

func TestGenerateDeterministic(t *testing.T) {
	t.Parallel()

	opts := options{Count: 25, Seed: 42, ChurnRate: 0.2}
	var first bytes.Buffer
	var second bytes.Buffer

	if err := generate(&first, opts); err != nil {
		t.Fatal(err)
	}
	if err := generate(&second, opts); err != nil {
		t.Fatal(err)
	}
	if first.String() != second.String() {
		t.Fatal("same seed and options must produce identical output")
	}
}

func TestGenerateCSVShape(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	if err := generate(&output, options{Count: 10, Seed: 7, ChurnRate: 0.5}); err != nil {
		t.Fatal(err)
	}

	rows, err := csv.NewReader(strings.NewReader(output.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 11 {
		t.Fatalf("rows=%d want header + 10 players", len(rows))
	}
	if got := strings.Join(rows[0], ","); got != "user_id,rolls_sink,avg_multiplier,about_to_churn" {
		t.Fatalf("unexpected header: %s", got)
	}
	for i, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("row %d has %d columns", i+1, len(row))
		}
		if !strings.HasPrefix(row[0], "player_") {
			t.Fatalf("row %d has non-synthetic id %q", i+1, row[0])
		}
		if row[3] != "true" && row[3] != "false" {
			t.Fatalf("row %d has invalid churn value %q", i+1, row[3])
		}
	}
}

func TestGenerateRejectsInvalidOptions(t *testing.T) {
	t.Parallel()

	for _, opts := range []options{
		{Count: 0, Seed: 1, ChurnRate: 0.1},
		{Count: 1, Seed: 1, ChurnRate: -0.1},
		{Count: 1, Seed: 1, ChurnRate: 1.1},
	} {
		var output bytes.Buffer
		if err := generate(&output, opts); err == nil {
			t.Fatalf("expected error for %+v", opts)
		}
	}
}
