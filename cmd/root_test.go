package cmd

import (
	"testing"

	"github.com/spf13/viper"
)

func TestNullValueOption(t *testing.T) {
	for _, tt := range []struct {
		name    string
		args    []string
		env     string
		enabled bool
		want    string
	}{
		{name: "omitted"},
		{name: "marker", args: []string{"--null-value", `\N`}, enabled: true, want: `\N`},
		{name: "empty", args: []string{"--null-value", ""}, enabled: true},
		{name: "environment", env: "NULL", enabled: true, want: "NULL"},
		{name: "empty overrides environment", args: []string{"--null-value="}, env: "NULL", enabled: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Cleanup(viper.Reset)
			t.Setenv("NULL_VALUE", tt.env)
			cmd := NewRootCoomand()
			if err := cmd.ParseFlags(tt.args); err != nil {
				t.Fatal(err)
			}
			if err := cmd.PreRunE(cmd, nil); err != nil {
				t.Fatal(err)
			}
			got := newImporter().NullValue
			if (got != nil) != tt.enabled {
				t.Fatalf("NULL conversion enabled = %t, want %t", got != nil, tt.enabled)
			}
			if got != nil && *got != tt.want {
				t.Errorf("NullValue = %q, want %q", *got, tt.want)
			}
		})
	}
}
