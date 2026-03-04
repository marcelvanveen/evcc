package templates

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestModbusMeterTemplateInjectsReversedParam(t *testing.T) {
	t.Parallel()

	tmpl, err := ByName(Meter, "eastron-sdm72")
	require.NoError(t, err)

	_, param := tmpl.ParamByName(ParamReversed)
	require.Equal(t, ParamReversed, param.Name)
	require.Equal(t, TypeBool, param.Type)
	require.Equal(t, "false", param.Default)
}

func TestModbusMeterTemplateRendersReversedFlag(t *testing.T) {
	t.Parallel()

	tmpl, err := ByName(Meter, "eastron-sdm72")
	require.NoError(t, err)

	res, _, err := tmpl.RenderResult(RenderModeInstance, map[string]any{
		"usage":      "grid",
		"template":   "eastron-sdm72",
		"modbus":     "rs485tcpip",
		"rs485tcpip": true,
		"id":         1,
		"host":       "localhost",
		"port":       502,
		"reversed":   true,
	})
	require.NoError(t, err)
	require.Contains(t, string(res), "\nreversed: true")
}
