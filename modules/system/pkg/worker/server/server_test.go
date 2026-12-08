package server

import (
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/stretchr/testify/require"
)

func TestWorkerQueueWeights(t *testing.T) {
	t.Run("YAML list", func(t *testing.T) {
		value := gvar.New([]any{map[string]any{"critical": 6}, map[string]any{"default": 3}, map[string]any{"low": 1}})
		require.Equal(t, map[string]int{"critical": 6, "default": 3, "low": 1}, workerQueueWeights(value))
	})
	t.Run("map", func(t *testing.T) {
		value := gvar.New(map[string]any{"notifications": 2, "disabled": 0})
		require.Equal(t, map[string]int{"notifications": 2}, workerQueueWeights(value))
	})
	t.Run("default", func(t *testing.T) {
		require.Equal(t, map[string]int{"critical": 6, "default": 3, "low": 1}, workerQueueWeights(gvar.New(nil)))
	})
}
