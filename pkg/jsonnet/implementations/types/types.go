package types

import "github.com/google/go-jsonnet"

// JsonnetEvaluator represents a struct that can evaluate Jsonnet code
// It is configured with import paths, external code and top-level arguments
type JsonnetEvaluator interface {
	EvaluateAnonymousSnippet(snippet string) (string, error)
	EvaluateFile(filename string) (string, error)
}

// JsonnetImplementation is a factory for JsonnetEvaluator
type JsonnetImplementation interface {
	MakeEvaluator(importPaths []string, extCode map[string]string, tlaCode map[string]string, maxStack int) JsonnetEvaluator
}

// NativeFunctionsImplementation is an optional capability of a
// JsonnetImplementation: creating an evaluator with additional native functions.
type NativeFunctionsImplementation interface {
	JsonnetImplementation

	// MakeEvaluatorWithNativeFunctions is like MakeEvaluator, but makes
	// nativeFunctions available to Jsonnet. They replace built-in native
	// functions of the same name. It fails if a native function is nil.
	MakeEvaluatorWithNativeFunctions(importPaths []string, extCode map[string]string, tlaCode map[string]string, maxStack int, nativeFunctions []*jsonnet.NativeFunction) (JsonnetEvaluator, error)
}
