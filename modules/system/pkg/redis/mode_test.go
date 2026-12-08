package redis

import (
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

func TestEnabled(t *testing.T) {
	original := g.Cfg().GetAdapter()
	t.Cleanup(func() { g.Cfg().SetAdapter(original) })
	for _, test := range []struct {
		name    string
		content string
		want    bool
	}{
		{"omitted", "{}", false},
		{"disabled", "{\"redis\":{\"enabled\":false}}", false},
		{"enabled", "{\"redis\":{\"enabled\":true}}", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			adapter, err := gcfg.NewAdapterContent(test.content)
			if err != nil {
				t.Fatal(err)
			}
			g.Cfg().SetAdapter(adapter)
			if got := Enabled(t.Context()); got != test.want {
				t.Fatalf("Enabled = %v, want %v", got, test.want)
			}
		})
	}
}
