package jsonnet

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"

	gojsonnet "github.com/google/go-jsonnet"
	"github.com/google/go-jsonnet/ast"
	"github.com/grafana/tanka/pkg/jsonnet/implementations/binary"
	"github.com/grafana/tanka/pkg/jsonnet/implementations/goimpl"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var jsonnetImpl = &goimpl.JsonnetGoImplementation{}

const importTreeResult = `[
   {
      "breed": "apple",
      "color": "red",
      "creates": "o2",
      "eats": "co2",
      "keeps": "the world healthy",
      "kind": "tree",
      "needs": "water",
      "size": "m"
   },
   {
      "breed": "cherry",
      "color": "red",
      "creates": "o2",
      "eats": "co2",
      "keeps": "the world healthy",
      "kind": "tree",
      "needs": "water",
      "size": "xs"
   },
   {
      "breed": "peach",
      "color": "orange",
      "creates": "o2",
      "eats": "co2",
      "keeps": "the world healthy",
      "kind": "tree",
      "needs": "water",
      "size": "s"
   }
]
`

const thisFileResult = `{
   "test": "testdata/thisFile/main.jsonnet"
}
`

// To be consistent with the jsonnet executable,
// when evaluating a file, `std.thisFile` should point to the given path
func TestEvaluateFile(t *testing.T) {
	result, err := EvaluateFile(t.Context(), jsonnetImpl, "testdata/thisFile/main.jsonnet", Opts{})
	assert.NoError(t, err)
	assert.Equal(t, thisFileResult, result)
}

func TestEvaluateFileWithInvalidBinary(t *testing.T) {
	binaryImpl := &binary.JsonnetBinaryImplementation{BinPath: "this-file-doesnt-exist"}
	result, err := EvaluateFile(t.Context(), binaryImpl, "testdata/thisFile/main.jsonnet", Opts{})
	assert.Equal(t, result, "")
	assert.ErrorIs(t, err, exec.ErrNotFound)
}

// This test requires jsonnet to be installed and available in the PATH
func TestEvaluateFileWithJsonnetBinary(t *testing.T) {
	binaryImpl := &binary.JsonnetBinaryImplementation{BinPath: "jsonnet"}
	result, err := EvaluateFile(t.Context(), binaryImpl, "testdata/thisFile/main.jsonnet", Opts{})
	assert.NoError(t, err)
	assert.Equal(t, thisFileResult, result)
}

func TestEvaluateFileDoesntExist(t *testing.T) {
	result, err := EvaluateFile(t.Context(), jsonnetImpl, "testdata/doesnt-exist/main.jsonnet", Opts{})
	assert.EqualError(t, err, "open testdata/doesnt-exist/main.jsonnet: no such file or directory")
	assert.Equal(t, "", result)
}

func TestEvaluateFileWithCaching(t *testing.T) {
	tmp, err := os.MkdirTemp("", "test-tanka-caching")
	require.NoError(t, err)
	defer os.RemoveAll(tmp)
	cachePath := filepath.Join(tmp, "cache") // Should be created during caching

	// Evaluate two files
	result, err := EvaluateFile(t.Context(), jsonnetImpl, "testdata/thisFile/main.jsonnet", Opts{CachePath: cachePath})
	assert.NoError(t, err)
	assert.Equal(t, thisFileResult, result)
	result, err = EvaluateFile(t.Context(), jsonnetImpl, "testdata/importTree/main.jsonnet", Opts{CachePath: cachePath})
	assert.NoError(t, err)
	assert.Equal(t, importTreeResult, result)

	// Check that we have two entries in the cache
	readCache, err := os.ReadDir(cachePath)
	require.NoError(t, err)
	assert.Len(t, readCache, 2)

	// Evaluate two files again, same result
	result, err = EvaluateFile(t.Context(), jsonnetImpl, "testdata/thisFile/main.jsonnet", Opts{CachePath: cachePath})
	assert.NoError(t, err)
	assert.Equal(t, thisFileResult, result)
	result, err = EvaluateFile(t.Context(), jsonnetImpl, "testdata/importTree/main.jsonnet", Opts{CachePath: cachePath})
	assert.NoError(t, err)
	assert.Equal(t, importTreeResult, result)

	// Modify the cache items
	for _, entry := range readCache {
		require.NoError(t, os.WriteFile(filepath.Join(cachePath, entry.Name()), []byte(entry.Name()), 0666))
	}

	// Evaluate two files again, modified cache is returned instead of the actual result
	result, err = EvaluateFile(t.Context(), jsonnetImpl, "testdata/thisFile/main.jsonnet", Opts{CachePath: cachePath})
	assert.NoError(t, err)
	assert.Equal(t, "BYfdlr1ZOVwiOfbd89JYTcK-eRQh05bi8ky3k1vVW5o=.json", result)
	result, err = EvaluateFile(t.Context(), jsonnetImpl, "testdata/importTree/main.jsonnet", Opts{CachePath: cachePath})
	assert.NoError(t, err)
	assert.Equal(t, "R_3hy-dRfOwXN-fezQ50ZF4dnrFcBcbQ9LztR_XWzJA=.json", result)
}

// The builtin `tk` library is served from memory, so hashing an environment
// that imports it must not try to read it from disk
func TestEvaluateFileWithCachingAndTkImport(t *testing.T) {
	cachePath := filepath.Join(t.TempDir(), "cache")

	for range 2 {
		result, err := EvaluateFile(t.Context(), jsonnetImpl, "testdata/tkImport/main.jsonnet", Opts{CachePath: cachePath})
		require.NoError(t, err)
		assert.JSONEq(t, `{"fruit": {"kind": "apple"}}`, result)
	}

	readCache, err := os.ReadDir(cachePath)
	require.NoError(t, err)
	assert.Len(t, readCache, 1)
}

func TestCloneNativeFunctions(t *testing.T) {
	nf := &gojsonnet.NativeFunction{Name: "original"}
	opts := Opts{NativeFunctions: []*gojsonnet.NativeFunction{nf}}

	clone := opts.Clone()
	clone.NativeFunctions[0] = &gojsonnet.NativeFunction{Name: "replaced"}

	assert.Same(t, nf, opts.NativeFunctions[0])
	assert.Nil(t, Opts{}.Clone().NativeFunctions)
}

func TestEvaluateNativeFunctionsWithFileCache(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "jsonnetfile.json"), []byte("{}"), 0o644))
	file := filepath.Join(dir, "main.jsonnet")
	require.NoError(t, os.WriteFile(file, []byte(`std.native('sha256')('x')`), 0o644))

	replaced := Opts{NativeFunctions: []*gojsonnet.NativeFunction{{
		Name:   "sha256",
		Params: ast.Identifiers{"s"},
		Func:   func([]any) (any, error) { return "replaced", nil },
	}}}
	cachePath := t.TempDir()
	cacheOpts := func(opts Opts, regexes ...*regexp.Regexp) Opts {
		opts.CachePath, opts.CachePathRegexes = cachePath, regexes
		return opts
	}
	cacheEntries := func() int {
		entries, err := os.ReadDir(cachePath)
		require.NoError(t, err)
		return len(entries)
	}

	// prime the cache with the default native function
	primed, err := EvaluateFile(t.Context(), jsonnetImpl, file, cacheOpts(Opts{}))
	require.NoError(t, err)
	assert.NotContains(t, primed, "replaced")
	require.Equal(t, 1, cacheEntries())

	// an active cache must neither return nor be updated with results of other native functions
	_, err = EvaluateFile(t.Context(), jsonnetImpl, file, cacheOpts(replaced))
	require.ErrorContains(t, err, "cannot be combined with CachePath")
	assert.Equal(t, 1, cacheEntries())

	// paths excluded from the cache evaluate with the replacement
	excluded, err := EvaluateFile(t.Context(), jsonnetImpl, file, cacheOpts(replaced, regexp.MustCompile("^no-match$")))
	require.NoError(t, err)
	assert.JSONEq(t, `"replaced"`, excluded)
	assert.Equal(t, 1, cacheEntries())

	// the replacement does not leak into the implementation
	again, err := EvaluateFile(t.Context(), jsonnetImpl, file, cacheOpts(Opts{}))
	require.NoError(t, err)
	assert.Equal(t, primed, again)
}
