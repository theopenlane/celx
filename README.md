[![Build status](https://badge.buildkite.com/6d095a66236ccdf1ae9d329188983057a961406f9fb5d36352.svg)](https://buildkite.com/theopenlane/celx)
[![Go Reference](https://pkg.go.dev/badge/github.com/theopenlane/celx.svg)](https://pkg.go.dev/github.com/theopenlane/celx)

# celx

`celx` provides helpers for working with [CEL](https://cel.dev) (Common Expression Language) expressions: building environments, compiling and evaluating expressions with a cached evaluator, and converting CEL values to JSON-compatible Go types.

## Install

```bash
go get github.com/theopenlane/celx
```

## Usage

```go
env, err := celx.NewEnv(celx.StrictEnvConfig(), cel.Variable("input", cel.DynType))
if err != nil {
	return err
}

eval := celx.NewEvaluator(env, celx.FastEvalConfig())
```

- `NewEnv` builds a `cel.Env` from an `EnvConfig`, use `StrictEnvConfig` for parser limits and extended validations
- `NewEvaluator` compiles and caches programs, then evaluates them with the limits in an `EvalConfig`
- `ToJSON`, `ToJSONMap`, and `BoolResult` convert results into plain Go values
- `NewNativeEntityEvaluator` evaluates expressions against Go structs

## Contributing

See the [contributing](.github/CONTRIBUTING.md) guide for more information.
