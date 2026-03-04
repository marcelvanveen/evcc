package templates

import "strings"

var modbusMeterReversedParam = Param{
	Name: ParamReversed,
	Description: TextLanguage{
		DE: "Richtung vertauscht",
		EN: "Direction reversed",
	},
	Help: TextLanguage{
		DE: "Vertauscht Import/Export sowie das Vorzeichen der Leistung",
		EN: "Swaps import/export and inverts the power sign",
	},
	Type:    TypeBool,
	Default: "false",
}

func (t *Template) InjectModbusMeterReversed() {
	if len(t.ModbusChoices()) == 0 {
		return
	}

	if _, p := t.ParamByName(ParamReversed); p.Name == ParamReversed {
		return
	}

	t.Params = append(t.Params, modbusMeterReversedParam)

	if !strings.Contains(t.Render, "\nreversed: {{ .reversed }}") {
		t.Render += "\nreversed: {{ .reversed }}"
	}
}
