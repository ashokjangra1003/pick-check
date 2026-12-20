package main

import (
	"fmt"
)

type Input struct {
	Expected map[string]int `json:"expected"`
	Scans    []string       `json:"scans"`
}

// CheckPick compares barcode scans with a picking list and highlight discrepancies.
func CheckPick(in Input) (map[string]int, error) {
	var zero map[string]int
	delta := map[string]int{}
	for code, n := range in.Expected {
		if n < 0 || code == "" {
			return zero, fmt.Errorf("invalid order")
		}
		delta[code] = n
	}
	for _, code := range in.Scans {
		if code == "" {
			return zero, fmt.Errorf("blank barcode")
		}
		delta[code]--
	}
	for code, n := range delta {
		if n == 0 {
			delete(delta, code)
		}
	}
	return delta, nil
}
