package helm

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeTestChart creates a minimal chart that contains a regular resource, a
// hook, a test and a CRD
func writeTestChart(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	files := map[string]string{
		"Chart.yaml": `
apiVersion: v2
name: test
version: 0.1.0
`,
		"crds/crd.yaml": `
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: tests.example.com
`,
		"templates/configmap.yaml": `
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ .Release.Name }}
  namespace: {{ .Release.Namespace }}
data:
  foo: {{ .Values.foo | quote }}
  kubeVersion: {{ .Capabilities.KubeVersion.Version | quote }}
  hasExample: {{ .Capabilities.APIVersions.Has "example.com/v1" | quote }}
`,
		"templates/hook.yaml": `
apiVersion: batch/v1
kind: Job
metadata:
  name: {{ .Release.Name }}-hook
  annotations:
    helm.sh/hook: pre-install
`,
		"templates/tests/test.yaml": `
apiVersion: v1
kind: Pod
metadata:
  name: {{ .Release.Name }}-test
  annotations:
    helm.sh/hook: test
`,
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
		require.NoError(t, os.WriteFile(path, []byte(content), 0644))
	}

	return dir
}

// TestExecHelmTemplate runs the actual `helm template`, making sure the flags
// Tanka uses behave the same across the supported Helm versions
func TestExecHelmTemplate(t *testing.T) {
	chart := writeTestChart(t)

	cases := []struct {
		name  string
		opts  TemplateOpts
		kinds []string
	}{
		{
			name:  "default",
			kinds: []string{"ConfigMap", "Job", "Pod"},
		},
		{
			name:  "include-crds",
			opts:  TemplateOpts{IncludeCRDs: true},
			kinds: []string{"ConfigMap", "CustomResourceDefinition", "Job", "Pod"},
		},
		{
			name:  "skip-tests",
			opts:  TemplateOpts{SkipTests: true},
			kinds: []string{"ConfigMap", "Job"},
		},
		{
			name:  "no-hooks",
			opts:  TemplateOpts{NoHooks: true},
			kinds: []string{"ConfigMap"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			list, err := ExecHelm{}.Template("release", chart, c.opts)
			require.NoError(t, err)

			var kinds []string
			for _, m := range list {
				kinds = append(kinds, m.Kind())
			}
			sort.Strings(kinds)
			assert.Equal(t, c.kinds, kinds)
		})
	}

	t.Run("values-and-capabilities", func(t *testing.T) {
		list, err := ExecHelm{}.Template("release", chart, TemplateOpts{
			Values:      map[string]interface{}{"foo": "bar"},
			APIVersions: []string{"example.com/v1"},
			KubeVersion: "1.30.0",
			Namespace:   "custom",
			NoHooks:     true,
		})
		require.NoError(t, err)
		require.Len(t, list, 1)

		assert.Equal(t, "release", list[0].Metadata().Name())
		assert.Equal(t, "custom", list[0].Metadata().Namespace())
		assert.Equal(t, map[string]interface{}{
			"foo":         "bar",
			"kubeVersion": "v1.30.0",
			"hasExample":  "true",
		}, list[0]["data"])
	})
}
