package main

import "testing"

func TestParsePercentRejectsOutsideRange(t *testing.T) {
	for _, raw := range []string{"0", "-1", "100.1", "250"} {
		if _, err := parsePercent(raw); err == nil {
			t.Fatalf("parsePercent(%q) accepted an invalid value", raw)
		}
	}
}

func TestParsePercentAcceptsEdges(t *testing.T) {
	for _, raw := range []string{"0.1", "85", "100"} {
		if _, err := parsePercent(raw); err != nil {
			t.Fatalf("parsePercent(%q) returned %v", raw, err)
		}
	}
}
