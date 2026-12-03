package system

import (
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"testing"
)

func TestDateRangeBounds(t *testing.T) {
	for _, tc := range []struct {
		name         string
		dates        []string
		start, until string
		invalid      bool
	}{
		{"no filter", nil, "", "", false},
		{"start only", []string{"2026-12-18"}, "2026-12-18 00:00:00", "", false},
		{"api log range", []string{"2026-12-18", "2027-01-17"}, "2026-12-18 00:00:00", "2027-01-18 00:00:00", false},
		{"department range", []string{"2026-12-11", "2027-01-20"}, "2026-12-11 00:00:00", "2027-01-21 00:00:00", false},
		{"new year", []string{"2026-12-31", "2026-12-31"}, "2026-12-31 00:00:00", "2027-01-01 00:00:00", false},
		{"leap day", []string{"2028-02-29", "2028-02-29"}, "2028-02-29 00:00:00", "2028-03-01 00:00:00", false},
		{"invalid start", []string{"2027-02-29"}, "", "", true},
		{"invalid end", []string{"2027-01-01", "bad"}, "", "", true},
		{"reversed", []string{"2027-01-02", "2027-01-01"}, "", "", true},
		{"extra date", []string{"2027-01-01", "2027-01-01", "2027-01-01"}, "", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start, until, err := dateRangeBounds(tc.dates)
			if tc.invalid {
				if !gerror.HasCode(err, gcode.CodeInvalidParameter) {
					t.Fatalf("expected invalid parameter, got %v", err)
				}
				return
			}
			if err != nil || start != tc.start || until != tc.until {
				t.Fatalf("got [%q, %q), err %v", start, until, err)
			}
		})
	}
}
