package goimpl

import (
	"fmt"

	"github.com/google/go-jsonnet"
	"github.com/grafana/tanka/pkg/jsonnet/implementations/types"
)

type JsonnetGoVM struct {
	vm *jsonnet.VM

	path string
}

func (vm *JsonnetGoVM) EvaluateAnonymousSnippet(snippet string) (string, error) {
	return vm.vm.EvaluateAnonymousSnippet(vm.path, snippet)
}

func (vm *JsonnetGoVM) EvaluateFile(filename string) (string, error) {
	return vm.vm.EvaluateFile(filename)
}

type JsonnetGoImplementation struct {
	Path string
}

func (i *JsonnetGoImplementation) MakeEvaluator(importPaths []string, extCode map[string]string, tlaCode map[string]string, maxStack int) types.JsonnetEvaluator {
	return &JsonnetGoVM{
		vm: MakeRawVM(importPaths, extCode, tlaCode, maxStack),

		path: i.Path,
	}
}

var _ types.NativeFunctionsImplementation = (*JsonnetGoImplementation)(nil)

func (i *JsonnetGoImplementation) MakeEvaluatorWithNativeFunctions(importPaths []string, extCode map[string]string, tlaCode map[string]string, maxStack int, nativeFunctions []*jsonnet.NativeFunction) (types.JsonnetEvaluator, error) {
	vm := MakeRawVM(importPaths, extCode, tlaCode, maxStack)
	for idx, nf := range nativeFunctions {
		if nf == nil {
			return nil, fmt.Errorf("nil native function at index %d", idx)
		}
		vm.NativeFunction(nf)
	}

	return &JsonnetGoVM{
		vm: vm,

		path: i.Path,
	}, nil
}
