package goimpl

import (
	"testing"

	"github.com/google/go-jsonnet"
	"github.com/stretchr/testify/require"
)

func TestJsonnetGoImplementation_MakeEvaluatorWithNativeFunctions(t *testing.T) {
	_, err := (&JsonnetGoImplementation{}).MakeEvaluatorWithNativeFunctions(nil, nil, nil, 0, []*jsonnet.NativeFunction{nil})
	require.ErrorContains(t, err, "nil native function at index 0")
}
