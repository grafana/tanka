package tanka

import (
	"os"
	"path/filepath"
	"testing"

	gojsonnet "github.com/google/go-jsonnet"
	"github.com/google/go-jsonnet/ast"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const nativeFunctionsJsonnet = `{
  cm: {
    apiVersion: 'v1',
    kind: 'ConfigMap',
    metadata: { name: 'native' },
    data: {
      helm: std.native('helmTemplate')('rel', './chart', {}),
      kustomize: std.native('kustomizeBuild')('./base', {}),
      sha: std.native('sha256')('tanka'),
    },
  },
}
`

const nativeFunctionsSpec = `{
  "apiVersion": "tanka.dev/v1alpha1",
  "kind": "Environment",
  "metadata": {"name": "native"},
  "spec": {"apiServer": "https://localhost", "namespace": "native"}
}`

func writeNativeFunctionsEnv(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "jsonnetfile.json"), []byte("{}"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "spec.json"), []byte(nativeFunctionsSpec), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.jsonnet"), []byte(nativeFunctionsJsonnet), 0o644))
	return dir
}

func renderNativeFunc(name string, params ast.Identifiers, prefix string) *gojsonnet.NativeFunction {
	return &gojsonnet.NativeFunction{
		Name:   name,
		Params: params,
		Func: func(args []any) (any, error) {
			return prefix + ":" + args[0].(string), nil
		},
	}
}

func TestShowNativeFunctions(t *testing.T) {
	dir := writeNativeFunctionsEnv(t)

	render := func(prefix string) Opts {
		return Opts{JsonnetOpts: JsonnetOpts{NativeFunctions: []*gojsonnet.NativeFunction{
			renderNativeFunc("helmTemplate", ast.Identifiers{"name", "chart", "opts"}, prefix+"-helm"),
			renderNativeFunc("kustomizeBuild", ast.Identifiers{"path", "opts"}, prefix+"-kustomize"),
		}}}
	}
	dataOf := func(opts Opts) map[string]any {
		list, err := Show(t.Context(), dir, opts)
		require.NoError(t, err)
		require.Len(t, list, 1)
		return list[0]["data"].(map[string]any)
	}

	a, b := dataOf(render("a")), dataOf(render("b"))

	assert.Equal(t, "a-helm:rel", a["helm"])
	assert.Equal(t, "a-kustomize:./base", a["kustomize"])
	assert.Equal(t, "b-helm:rel", b["helm"])
	assert.Equal(t, "b-kustomize:./base", b["kustomize"])
	// natives that are not replaced keep their default implementation
	assert.Equal(t, "43de5202fd037702d20a6993f61487be3302dfaef65b632d3ff85e0b7df5cbac", a["sha"])
}

func TestShowNativeFunctionsErrors(t *testing.T) {
	dir := writeNativeFunctionsEnv(t)
	failing := &gojsonnet.NativeFunction{
		Name:   "helmTemplate",
		Params: ast.Identifiers{"name", "chart", "opts"},
		Func:   func([]any) (any, error) { return nil, assert.AnError },
	}
	binary := filepath.Join(t.TempDir(), "jsonnet")
	require.NoError(t, os.WriteFile(binary, nil, 0o755))

	tests := []struct {
		name    string
		opts    Opts
		wantErr string
	}{
		{
			name:    "callback error",
			opts:    Opts{JsonnetOpts: JsonnetOpts{NativeFunctions: []*gojsonnet.NativeFunction{failing}}},
			wantErr: assert.AnError.Error(),
		},
		{
			name: "binary implementation",
			opts: Opts{
				JsonnetImplementation: "binary:" + binary,
				JsonnetOpts:           JsonnetOpts{NativeFunctions: []*gojsonnet.NativeFunction{failing}},
			},
			wantErr: "does not support custom native functions",
		},
		{
			name: "file cache",
			opts: Opts{JsonnetOpts: JsonnetOpts{
				CachePath:       t.TempDir(),
				NativeFunctions: []*gojsonnet.NativeFunction{failing},
			}},
			wantErr: "cannot be combined with CachePath",
		},
		{
			name:    "nil function",
			opts:    Opts{JsonnetOpts: JsonnetOpts{NativeFunctions: []*gojsonnet.NativeFunction{nil}}},
			wantErr: "nil native function",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Show(t.Context(), dir, tt.opts)
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}
