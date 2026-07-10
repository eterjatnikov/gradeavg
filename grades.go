package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

// ErrEmptyCSV means the reader had no header row to work with.
var ErrEmptyCSV = errors.New("grades: empty csv")

// Weights maps a gradebook column to its share of the final average.
type Weights map[string]float64

// LoadWeights reads a JSON object of column -> weight from disk.
func LoadWeights(path string) (Weights, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read weights: %w", err)
	}
	var w Weights
	if err := json.Unmarshal(raw, &w); err != nil {
		return nil, fmt.Errorf("parse weights: %w", err)
	}
	if err := w.Validate(); err != nil {
		return nil, err
	}
	return w, nil
}

// Validate rejects empty maps and weights that are negative or not finite.
func (w Weights) Validate() error {
	if len(w) == 0 {
		return errors.New("weights: no columns given")
	}
	for name, v := range w {
		if strings.TrimSpace(name) == "" {
			return errors.New("weights: blank column name")
		}
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return fmt.Errorf("weights: bad value for %q", name)
		}
	}
	return nil
}

// Result is one student's weighted average.
type Result struct {
	Student string   `json:"student"`
	Average float64  `json:"average"`
	Used    []string `json:"used"`
	Skipped []string `json:"skipped"`
}

// Compute reads wide-format rows (student plus one column per assignment) and
// returns one Result per student, sorted by name. Blank or non-numeric cells
// are skipped and the remaining weights are renormalised.
func Compute(r io.Reader, w Weights) ([]Result, error) {
	if err := w.Validate(); err != nil {
		return nil, err
	}
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1

	header, err := reader.Read()
	if err == io.EOF {
		return nil, ErrEmptyCSV
	}
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if len(header) < 2 {
		return nil, errors.New("grades: need a student column and at least one grade column")
	}

	index := make(map[string]int, len(header))
	for i, name := range header {
		index[strings.TrimSpace(name)] = i
	}
	for name := range w {
		if _, ok := index[name]; !ok {
			return nil, fmt.Errorf("weights: column %q missing from csv", name)
		}
	}

	var out []Result
	line := 1
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", line, err)
		}
		res, err := scoreRow(row, w, index)
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", line, err)
		}
		out = append(out, res)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Student < out[j].Student })
	return out, nil
}

func scoreRow(row []string, w Weights, index map[string]int) (Result, error) {
	if len(row) == 0 || strings.TrimSpace(row[0]) == "" {
		return Result{}, errors.New("missing student name")
	}
	res := Result{Student: strings.TrimSpace(row[0]), Used: []string{}, Skipped: []string{}}
	var sum, total float64
	for name, weight := range w {
		pos := index[name]
		cell := ""
		if pos < len(row) {
			cell = strings.TrimSpace(row[pos])
		}
		if cell == "" {
			res.Skipped = append(res.Skipped, name)
			continue
		}
		value, err := strconv.ParseFloat(cell, 64)
		if err != nil {
			return Result{}, fmt.Errorf("column %q: %w", name, err)
		}
		if value < 0 {
			return Result{}, fmt.Errorf("column %q: negative score", name)
		}
		sum += value * weight
		total += weight
		res.Used = append(res.Used, name)
	}
	sort.Strings(res.Used)
	sort.Strings(res.Skipped)
	if total > 0 {
		res.Average = math.Round(sum/total*100) / 100
	}
	return res, nil
}
