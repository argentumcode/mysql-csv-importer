package csvimport

import "testing"

func TestFieldValue(t *testing.T) {
	marker, empty := `\N`, ""
	for _, tt := range []struct {
		name      string
		nullValue *string
		input     string
		want      any
	}{
		{"default empty", nil, "", ""},
		{"default marker", nil, marker, marker},
		{"marker", &marker, marker, nil},
		{"empty string", &marker, "", ""},
		{"case sensitive", &marker, `\n`, `\n`},
		{"preserve whitespace", &marker, ` \N`, ` \N`},
		{"empty marker", &empty, "", nil},
		{"nonempty field", &empty, "NULL", "NULL"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			importer := NewCSVImporter()
			importer.NullValue = tt.nullValue
			if got := importer.fieldValue(tt.input); got != tt.want {
				t.Errorf("fieldValue(%q) = %#v, want %#v", tt.input, got, tt.want)
			}
		})
	}
}
