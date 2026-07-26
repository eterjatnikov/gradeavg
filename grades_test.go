package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleCSV = "student,quiz,exam,essay\nada,90,80,\nbob,70,,60\n"

func TestComputeRenormalises(t *testing.T) {
	w := Weights{"quiz": 0.3, "exam": 0.5, "essay": 0.2}
	got, err := Compute(strings.NewReader(sampleCSV), w)
	if err != nil {
		t.Fatalf("compute: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 results, got %d", len(got))
	}
	if got[0].Student != "ada" {
		t.Fatalf("want ada first, got %q", got[0].Student)
	}
	if got[0].Average != 83.75 {
		t.Fatalf("ada average: want 83.75, got %v", got[0].Average)
	}
	if len(got[0].Skipped) != 1 || got[0].Skipped[0] != "essay" {
		t.Fatalf("ada skipped: %v", got[0].Skipped)
	}
	if got[1].Average != 66 {
		t.Fatalf("bob average: want 66, got %v", got[1].Average)
	}
}

func TestComputeRejectsUnknownWeightColumn(t *testing.T) {
	_, err := Compute(strings.NewReader(sampleCSV), Weights{"final": 1})
	if err == nil {
		t.Fatal("want error for column missing from csv")
	}
	if !strings.Contains(err.Error(), "final") {
		t.Fatalf("error should name the column: %v", err)
	}
}

func TestComputeRejectsNegativeScore(t *testing.T) {
	body := "student,quiz\nada,-5\n"
	_, err := Compute(strings.NewReader(body), Weights{"quiz": 1})
	if err == nil {
		t.Fatal("want error for negative score")
	}
}

func TestWeightsValidate(t *testing.T) {
	cases := []struct {
		name string
		w    Weights
		ok   bool
	}{
		{"empty", Weights{}, false},
		{"negative", Weights{"quiz": -1}, false},
		{"zero", Weights{"quiz": 0}, true},
		{"normal", Weights{"quiz": 0.4, "exam": 0.6}, true},
	}
	for _, tc := range cases {
		err := tc.w.Validate()
		if tc.ok && err != nil {
			t.Errorf("%s: unexpected error %v", tc.name, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("%s: want error", tc.name)
		}
	}
}

func TestRunAcceptsTrailingFlags(t *testing.T) {
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "grades.csv")
	wPath := filepath.Join(dir, "w.json")
	if err := os.WriteFile(csvPath, []byte(sampleCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wPath, []byte(`{"quiz":1,"exam":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf strings.Builder
	if err := run([]string{csvPath, "--weights", wPath}, &out, &errBuf); err != nil {
		t.Fatalf("run: %v (%s)", err, errBuf.String())
	}
	if !strings.Contains(out.String(), "ada") || !strings.Contains(out.String(), "student") {
		t.Fatalf("table output looks wrong: %q", out.String())
	}
}

func TestRunFiltersWithMin(t *testing.T) {
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "grades.csv")
	wPath := filepath.Join(dir, "w.json")
	if err := os.WriteFile(csvPath, []byte(sampleCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wPath, []byte(`{"quiz":1,"exam":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf strings.Builder
	if err := run([]string{csvPath, "--weights", wPath, "--min", "80", "--json"}, &out, &errBuf); err != nil {
		t.Fatalf("run: %v (%s)", err, errBuf.String())
	}
	if strings.Contains(out.String(), "bob") {
		t.Fatalf("bob should be filtered out: %q", out.String())
	}
}
