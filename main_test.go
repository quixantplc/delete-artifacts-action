package main

import "testing"

// A valid positive number must come back as a value: run_id and max_bytes depend on it.
func TestParseOptionalInt64(t *testing.T) {
	cases := []struct {
		input string
		want  int64
		isNil bool
	}{
		{"47104437451", 47104437451, false},
		{"1", 1, false},
		{"", 0, true},
		{"0", 0, true},
		{"-5", 0, true},
		{"abc", 0, true},
	}
	for _, c := range cases {
		got := parseOptionalInt64(c.input)
		if c.isNil {
			if got != nil {
				t.Errorf("parseOptionalInt64(%q) = %d, want nil", c.input, *got)
			}
			continue
		}
		if got == nil || *got != c.want {
			t.Errorf("parseOptionalInt64(%q) = %v, want %d", c.input, got, c.want)
		}
	}
}
