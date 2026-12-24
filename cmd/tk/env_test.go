package main

import (
	"testing"

	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/grafana/tanka/pkg/spec/v1alpha1"
)

func TestUpdateEnvSpecInjectLabels(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		existing bool
		want     bool
	}{
		{name: "unrelated flag keeps true", args: []string{"--namespace", "other"}, existing: true, want: true},
		{name: "no flags keeps true", args: nil, existing: true, want: true},
		{name: "explicit false disables", args: []string{"--inject-labels=false"}, existing: true, want: false},
		{name: "explicit true enables", args: []string{"--inject-labels"}, existing: false, want: true},
		{name: "unrelated flag keeps false", args: []string{"--namespace", "other"}, existing: false, want: false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tmp := v1alpha1.Environment{}
			fs := pflag.NewFlagSet("env-set", pflag.ContinueOnError)
			envSettingsFlags(&tmp, fs)
			require.NoError(t, fs.Parse(c.args))

			cfg := v1alpha1.New()
			cfg.Spec.Namespace = "default"
			cfg.Spec.InjectLabels = c.existing

			updateEnvSpec(fs, &tmp, cfg)
			assert.Equal(t, c.want, cfg.Spec.InjectLabels)
		})
	}
}
