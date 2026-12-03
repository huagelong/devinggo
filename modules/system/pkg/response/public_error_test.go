package response

import (
	"errors"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"testing"
)

func TestPublicErrorCode(t *testing.T) {
	dbErr := gerror.WrapCode(gcode.CodeDbOperationError, errors.New("driver details"), "SELECT secret_column FROM private_table")
	for _, tc := range []struct {
		name    string
		err     error
		want    gcode.Code
		message string
	}{
		{"database failure", dbErr, gcode.CodeDbOperationError, gcode.CodeDbOperationError.Message()},
		{"wrapped database failure", gerror.Wrap(dbErr, "list failed"), gcode.CodeDbOperationError, gcode.CodeDbOperationError.Message()},
		{"validation message", gerror.NewCode(gcode.CodeInvalidParameter, "Invalid date range"), gcode.CodeInvalidParameter, "Invalid date range"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := publicErrorCode(tc.err)
			if got.Code() != tc.want.Code() || got.Message() != tc.message {
				t.Fatalf("unexpected public error: %v", got)
			}
		})
	}
}
