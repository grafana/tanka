package helm

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/grafana/tanka/pkg/kubernetes/manifest"
)

const calledFrom = "/my/path/here"
const kubeVersion = "1.18.0"

type MockHelm struct {
	mock.Mock
	templateCommandArgs []string
}

// fulfill the Helm interface
func (m *MockHelm) Pull(chart, version string, opts PullOpts) error {
	args := m.Called(chart, version, opts)
	return args.Error(0)
}

func (m *MockHelm) RepoUpdate(opts Opts) error {
	args := m.Called(opts)
	return args.Error(0)
}

func (m *MockHelm) Template(name, chart string, opts TemplateOpts) (manifest.List, error) {
	args := m.Called(name, chart, opts)

	// figure out what arguments `helm template` would be called with and save
	// them
	execHelm := &ExecHelm{}
	cmdArgs := execHelm.templateCommandArgs(name, chart, opts)
	m.templateCommandArgs = cmdArgs

	return args.Get(0).(manifest.List), args.Error(1)
}

func (m *MockHelm) ChartExists(chart string, opts *JsonnetOpts) (string, error) {
	args := m.Called(chart, opts)
	return args.String(0), args.Error(1)
}

func (m *MockHelm) SearchRepo(chart, currVersion string, opts Opts) (ChartSearchVersions, error) {
	args := m.Called(chart, currVersion, opts)
	return args.Get(0).(ChartSearchVersions), args.Error(1)
}

func callNativeFunction(t *testing.T, expectedHelmTemplateOptions TemplateOpts, inputOptionsFromJsonnet map[string]interface{}) []string {
	t.Helper()

	helmMock := &MockHelm{}

	helmMock.On(
		"ChartExists",
		"exampleChartPath",
		mock.AnythingOfType("*helm.JsonnetOpts")).
		Return("/full/chart/path", nil).
		Once()

	// this verifies that the helmMock.Template() method is called with the
	// correct arguments, i.e. includeCrds: true is set by default
	helmMock.On("Template", "example-chart-name", "/full/chart/path", expectedHelmTemplateOptions).
		Return(manifest.List{}, nil).
		Once()

	nf := NativeFunc(helmMock)
	require.NotNil(t, nf)

	// the mandatory parameters to helm.template() in Jsonnet
	params := []string{
		"example-chart-name",
		"exampleChartPath",
	}

	// mandatory parameters + the k-v pairs from the Jsonnet input
	paramsInterface := make([]interface{}, 3)
	paramsInterface[0] = params[0]
	paramsInterface[1] = params[1]
	paramsInterface[2] = inputOptionsFromJsonnet

	_, err := nf.Func(paramsInterface)

	require.NoError(t, err)

	helmMock.AssertExpectations(t)

	return helmMock.templateCommandArgs
}

// TestDefaultCommandineFlagsIncludeCrds tests that the includeCrds flag is set
// to true by default
func TestDefaultCommandLineFlagsIncludeCrds(t *testing.T) {
	// we will check that the template function is called with these options,
	// i.e. that includeCrds got set to true. This is not us passing an input,
	// we are asserting here that the template function is called with these
	// options.
	expectedHelmTemplateOptions := TemplateOpts{
		KubeVersion: kubeVersion,
		IncludeCRDs: true,
	}

	// the options to helm.template(), which are a Jsonnet object, turned into a
	// go map[string]interface{}. we do not set includeCrds here, so it should
	// be true by default
	inputOptionsFromJsonnet := make(map[string]interface{})
	inputOptionsFromJsonnet["calledFrom"] = calledFrom
	inputOptionsFromJsonnet["kubeVersion"] = kubeVersion

	args := callNativeFunction(t, expectedHelmTemplateOptions, inputOptionsFromJsonnet)

	// finally check that the actual command line arguments we will pass to
	// `helm template` contain the --include-crds flag
	require.Contains(t, args, "--include-crds")
}

// TestIncludeCrdsFalse tests that the includeCrds flag is can be set to false,
// and this makes it to the helm.Template() method call
func TestIncludeCrdsFalse(t *testing.T) {
	// we will check that the template function is called with these options,
	// i.e. that includeCrds got set to false. This is not us passing an input,
	// we are asserting here that the template function is called with these
	// options.
	expectedHelmTemplateOptions := TemplateOpts{
		KubeVersion: kubeVersion,
		IncludeCRDs: false,
	}

	// the options to helm.template(), which are a Jsonnet object, turned into a
	// go map[string]interface{}. we explicitly set includeCrds to false here
	inputOptionsFromJsonnet := make(map[string]interface{})
	inputOptionsFromJsonnet["calledFrom"] = calledFrom
	inputOptionsFromJsonnet["kubeVersion"] = kubeVersion
	inputOptionsFromJsonnet["includeCrds"] = false

	args := callNativeFunction(t, expectedHelmTemplateOptions, inputOptionsFromJsonnet)

	// finally check that the actual command line arguments we will pass to
	// `helm template` don't contain the --include-crds flag
	require.NotContains(t, args, "--include-crds")
}

// TestTemplateCachingWorks tests that calling template with the same chart and values twice will
// use the cached version the second time.
func TestTemplateCachingWorks(t *testing.T) {
	values := map[string]interface{}{"testkey": "testvalue"}
	expectedHelmTemplateOptions := TemplateOpts{
		Values:      values,
		KubeVersion: kubeVersion,
		IncludeCRDs: true,
	}
	inputOptionsFromJsonnet := make(map[string]interface{})
	inputOptionsFromJsonnet["values"] = values
	inputOptionsFromJsonnet["calledFrom"] = calledFrom
	inputOptionsFromJsonnet["kubeVersion"] = kubeVersion

	helmMock := &MockHelm{}
	// ChartExists called on both function calls, only template is cached
	helmMock.On(
		"ChartExists",
		"exampleChartPath",
		mock.AnythingOfType("*helm.JsonnetOpts")).
		Return("/full/chart/path", nil).
		Twice()
	// this verifies that the helmMock.Template() method is called with the
	// correct arguments and only a single time.
	helmMock.On("Template", "example-chart-name", "/full/chart/path", expectedHelmTemplateOptions).
		Return(manifest.List{}, nil).
		Once()

	nf := NativeFunc(helmMock)
	require.NotNil(t, nf)

	// the mandatory parameters to helm.template() in Jsonnet
	params := []string{
		"example-chart-name",
		"exampleChartPath",
	}

	// mandatory parameters + the k-v pairs from the Jsonnet input
	paramsInterface := make([]interface{}, 3)
	paramsInterface[0] = params[0]
	paramsInterface[1] = params[1]
	paramsInterface[2] = inputOptionsFromJsonnet

	_, err := nf.Func(paramsInterface)
	firstCommandArgs := helmMock.TestData().Get("templateCommandArgs").StringSlice()
	require.NoError(t, err)
	_, err = nf.Func(paramsInterface)
	secondCommandArgs := helmMock.TestData().Get("templateCommandArgs").StringSlice()
	require.NoError(t, err)

	helmMock.AssertExpectations(t)

	// Verify command line args are same between the two calls
	require.Equal(t, firstCommandArgs, secondCommandArgs)
}

// TestTemplateCacheResolvesCalledFrom tests that two charts at the same path
// relative to their callers don't share a cache entry.
func TestTemplateCacheResolvesCalledFrom(t *testing.T) {
	configMap := func(name string) manifest.Manifest {
		return manifest.Manifest{
			"apiVersion": "v1",
			"kind":       "ConfigMap",
			"metadata":   map[string]interface{}{"name": name},
		}
	}

	helmMock := &MockHelm{}
	for _, lib := range []string{"liba", "libb"} {
		helmMock.On(
			"ChartExists",
			"./charts/web",
			mock.MatchedBy(func(opts *JsonnetOpts) bool { return opts.CalledFrom == "/"+lib+"/main.libsonnet" })).
			Return("/"+lib+"/charts/web", nil).
			Once()
		helmMock.On("Template", "called-from-chart", "/"+lib+"/charts/web", TemplateOpts{IncludeCRDs: true}).
			Return(manifest.List{configMap(lib)}, nil).
			Once()
	}

	nf := NativeFunc(helmMock)
	call := func(calledFrom string) interface{} {
		out, err := nf.Func([]interface{}{
			"called-from-chart",
			"./charts/web",
			map[string]interface{}{"calledFrom": calledFrom},
		})
		require.NoError(t, err)
		return out
	}

	outA := call("/liba/main.libsonnet")
	outB := call("/libb/main.libsonnet")

	helmMock.AssertExpectations(t)
	require.Contains(t, outA, "config_map_liba")
	require.Contains(t, outB, "config_map_libb")
}

// TestTemplateCacheNameFormat tests that the same chart rendered with another
// nameFormat isn't served from the cache, as the keys of the output differ.
func TestTemplateCacheNameFormat(t *testing.T) {
	helmMock := &MockHelm{}
	helmMock.On("ChartExists", "./charts/web", mock.AnythingOfType("*helm.JsonnetOpts")).
		Return("/lib/charts/web", nil)
	helmMock.On("Template", "name-format-chart", "/lib/charts/web", TemplateOpts{IncludeCRDs: true}).
		Return(manifest.List{{
			"apiVersion": "v1",
			"kind":       "ConfigMap",
			"metadata":   map[string]interface{}{"name": "web"},
		}}, nil)

	nf := NativeFunc(helmMock)
	call := func(nameFormat string) interface{} {
		out, err := nf.Func([]interface{}{
			"name-format-chart",
			"./charts/web",
			map[string]interface{}{"calledFrom": calledFrom, "nameFormat": nameFormat},
		})
		require.NoError(t, err)
		return out
	}

	require.Contains(t, call("first_{{ .metadata.name }}"), "first_web")
	require.Contains(t, call("second_{{ .metadata.name }}"), "second_web")
}

// TestTemplateKey tests that every input is part of the key, and that the
// boundaries between them matter.
func TestTemplateKey(t *testing.T) {
	seen := map[string][]string{}
	for _, in := range [][]string{
		{"web", "/lib/charts/web", ""},
		{"web", "/other/charts/web", ""},
		{"web", "/lib/charts/web", "{{ .metadata.name }}"},
		{"web/lib", "/charts/web", ""},
		{"web", "/lib/charts", "/web"},
	} {
		key, err := templateKey(in[0], in[1], in[2], TemplateOpts{})
		require.NoError(t, err)
		require.NotContains(t, seen, key, "%q has the same key as %q", in, seen[key])
		seen[key] = in
	}
}

type templateData struct {
	chartName  string
	chartPath  string
	nameFormat string
	opts       TemplateOpts
}

var templateTestCases = []struct {
	name       string
	data       templateData
	errMessage string
}{
	{
		name: "emptyData",
		data: templateData{
			chartName: "testChart",
			chartPath: "./chart/path",
			opts:      TemplateOpts{},
		},
	},
	{
		name: "fullData",
		data: templateData{
			chartName:  "bigChart",
			chartPath:  "./chart/bigPath",
			nameFormat: DefaultNameFormat,
			opts: TemplateOpts{
				map[string]interface{}{
					"installCRDs": true,
					"multitenancy": map[string]interface{}{
						"enabled":               false,
						"defaultServiceAccount": "default",
						"privileged":            false,
					},
					"clusterDomain": "cluster.local",
					"cli": map[string]interface{}{
						"image":        "test-image.io",
						"nodeSelector": map[string]interface{}{},
						"tolerations":  []interface{}{},
					},
					"baz": []int32{12, 13},
				},
				[]string{"asdf", "qwer", "zxcv"},
				true,
				false,
				"version",
				"namespace",
				false,
			},
		},
	},
}

func BenchmarkTemplateKey(b *testing.B) {
	for _, c := range templateTestCases {
		b.Run(c.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				// nolint:errcheck
				templateKey(c.data.chartName, c.data.chartPath, c.data.nameFormat, c.data.opts)
			}
		})
	}
}
