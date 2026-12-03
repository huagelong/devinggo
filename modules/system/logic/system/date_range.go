package system

import (
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

// whereDateRange includes both selected calendar days, at any database timestamp precision.
func whereDateRange(m *gdb.Model, column string, dates []string) (*gdb.Model, error) {
	start, until, err := dateRangeBounds(dates)
	if err != nil {
		return nil, err
	}
	if start != "" {
		m = m.WhereGTE(column, start)
	}
	if until != "" {
		m = m.WhereLT(column, until)
	}
	return m, nil
}

func dateRangeBounds(dates []string) (string, string, error) {
	if len(dates) == 0 {
		return "", "", nil
	}
	start, err := time.Parse(time.DateOnly, dates[0])
	if err != nil {
		return "", "", gerror.NewCode(gcode.CodeInvalidParameter, "Invalid date range")
	}
	if len(dates) == 1 {
		return start.Format(time.DateTime), "", nil
	}
	end, err := time.Parse(time.DateOnly, dates[1])
	if len(dates) != 2 || err != nil || end.Before(start) {
		return "", "", gerror.NewCode(gcode.CodeInvalidParameter, "Invalid date range")
	}
	return start.Format(time.DateTime), end.AddDate(0, 0, 1).Format(time.DateTime), nil
}
