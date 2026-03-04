package meter

import (
	"testing"

	"github.com/evcc-io/evcc/api"
	"github.com/evcc-io/evcc/plugin"
	"github.com/stretchr/testify/require"
)

func TestNewConfigurableFromConfigReversed(t *testing.T) {
	t.Parallel()

	m, err := NewConfigurableFromConfig(t.Context(), map[string]any{
		"reversed": true,
		"power": map[string]any{
			"source": "const",
			"value":  "123.4",
		},
		"currents": []plugin.Config{
			{Source: "const", Other: map[string]any{"value": "1"}},
			{Source: "const", Other: map[string]any{"value": "2"}},
			{Source: "const", Other: map[string]any{"value": "3"}},
		},
		"powers": []plugin.Config{
			{Source: "const", Other: map[string]any{"value": "10"}},
			{Source: "const", Other: map[string]any{"value": "20"}},
			{Source: "const", Other: map[string]any{"value": "30"}},
		},
	})
	require.NoError(t, err)

	p, err := m.CurrentPower()
	require.NoError(t, err)
	require.Equal(t, -123.4, p)

	c, ok := m.(api.PhaseCurrents)
	require.True(t, ok)
	l1, l2, l3, err := c.Currents()
	require.NoError(t, err)
	require.Equal(t, -1.0, l1)
	require.Equal(t, -2.0, l2)
	require.Equal(t, -3.0, l3)

	pp, ok := m.(api.PhasePowers)
	require.True(t, ok)
	l1, l2, l3, err = pp.Powers()
	require.NoError(t, err)
	require.Equal(t, -10.0, l1)
	require.Equal(t, -20.0, l2)
	require.Equal(t, -30.0, l3)
}

func TestReverseMBMDMeasurement(t *testing.T) {
	t.Parallel()

	testcases := map[string]string{
		"Power":          "-Power",
		"-Power":         "Power",
		"PowerL1":        "-PowerL1",
		"Import":         "Export",
		"Export":         "Import",
		"ImportPower":    "ExportPower",
		"-ExportPower":   "-ImportPower",
		"ReactiveImport": "ReactiveExport",
	}

	for in, out := range testcases {
		require.Equal(t, out, reverseMBMDMeasurement(in), in)
	}
}
