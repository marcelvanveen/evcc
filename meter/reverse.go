package meter

import "strings"

func reverseFloatGetter(g func() (float64, error)) func() (float64, error) {
	if g == nil {
		return nil
	}

	return func() (float64, error) {
		f, err := g()
		return -f, err
	}
}

func reversePhaseGetter(g func() (float64, float64, float64, error)) func() (float64, float64, float64, error) {
	if g == nil {
		return nil
	}

	return func() (float64, float64, float64, error) {
		l1, l2, l3, err := g()
		return -l1, -l2, -l3, err
	}
}

func reverseMBMDMeasurement(name string) string {
	base, invert := strings.CutPrefix(name, "-")

	switch {
	case strings.HasPrefix(base, "ReactiveImport"):
		base = "ReactiveExport" + strings.TrimPrefix(base, "ReactiveImport")
	case strings.HasPrefix(base, "ReactiveExport"):
		base = "ReactiveImport" + strings.TrimPrefix(base, "ReactiveExport")
	case strings.HasPrefix(base, "Import"):
		base = "Export" + strings.TrimPrefix(base, "Import")
	case strings.HasPrefix(base, "Export"):
		base = "Import" + strings.TrimPrefix(base, "Export")
	default:
		invert = !invert
	}

	if invert {
		return "-" + base
	}

	return base
}
