package celx

import (
	"context"
	"errors"
	"testing"
	"time"

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/common/types"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func newTestEvaluator(t *testing.T, envCfg EnvConfig, evalCfg EvalConfig, vars ...cel.EnvOption) *Evaluator {
	t.Helper()

	env, err := NewEnv(envCfg, vars...)
	assert.NilError(t, err)

	return NewEvaluator(env, evalCfg)
}

func TestEvaluatorCompileProgram(t *testing.T) {
	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{})

	ast, issues := eval.Compile("1 + 1")
	assert.Check(t, issues.Err())

	_, err := eval.Program(ast)
	assert.Check(t, err)

	_, issues = eval.Compile("1 +")
	assert.Check(t, issues.Err() != nil)
}

func TestEvaluatorEvaluateValue(t *testing.T) {
	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{Timeout: 100 * time.Millisecond})

	out, _, err := eval.Evaluate(context.Background(), "1 + 1", nil)
	assert.Check(t, err)
	assert.Check(t, is.Equal(types.Int(2), out))
}

func TestEvaluatorEvaluateTimeout(t *testing.T) {
	eval := newTestEvaluator(t, EnvConfig{ComprehensionNestingLimit: 2}, EvalConfig{
		Timeout:                 1 * time.Nanosecond,
		InterruptCheckFrequency: 1,
	})

	// Force evaluation work in a comprehension to trigger the timeout check
	_, _, err := eval.Evaluate(context.Background(), "[1].map(x, [2].map(y, x + y))", nil)
	assert.Check(t, err != nil)
	assert.Check(t, errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled))
}

func TestEvaluatorEvaluateJSONMap(t *testing.T) {
	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{Timeout: 100 * time.Millisecond})

	out, err := eval.EvaluateJSONMap(context.Background(), `{"status": "ok", "count": 2}`, nil)
	assert.Check(t, err)
	assert.Check(t, is.Equal("ok", out["status"]))
	assert.Check(t, is.Equal(float64(2), out["count"]))

	_, err = eval.EvaluateJSONMap(context.Background(), `"nope"`, nil)
	assert.Check(t, err != nil)
	assert.Check(t, errors.Is(err, ErrJSONMapExpected))
}

func TestEvaluatorProgramCacheBounded(t *testing.T) {
	const cacheSize = 2

	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{Timeout: 100 * time.Millisecond, ProgramCacheSize: cacheSize})

	for _, expression := range []string{"1 + 1", "2 + 2", "3 + 3"} {
		_, _, err := eval.Evaluate(context.Background(), expression, nil)
		assert.Check(t, err)
	}

	assert.Check(t, is.Equal(cacheSize, eval.programCache.Len()))
	assert.Check(t, !eval.programCache.Contains("1 + 1"))
	assert.Check(t, eval.programCache.Contains("3 + 3"))
}

func TestEvaluatorProgramCacheDefaultSize(t *testing.T) {
	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{})

	assert.Check(t, is.Equal(DefaultProgramCacheSize, eval.config.ProgramCacheSize))
	assert.Check(t, is.Equal(DefaultProgramCacheSize, FastEvalConfig().ProgramCacheSize))
}

func TestEvaluatorProgramCacheEvictsLeastRecentlyUsed(t *testing.T) {
	const cacheSize = 2

	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{Timeout: 100 * time.Millisecond, ProgramCacheSize: cacheSize})

	for _, expression := range []string{"1 + 1", "2 + 2", "1 + 1", "3 + 3"} {
		_, _, err := eval.Evaluate(context.Background(), expression, nil)
		assert.Check(t, err)
	}

	assert.Check(t, eval.programCache.Contains("1 + 1"))
	assert.Check(t, !eval.programCache.Contains("2 + 2"))
	assert.Check(t, eval.programCache.Contains("3 + 3"))
}

func TestEvaluatorProgramCacheSkipsFailedCompile(t *testing.T) {
	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{Timeout: 100 * time.Millisecond})

	_, _, err := eval.Evaluate(context.Background(), "1 +", nil)
	assert.Check(t, is.ErrorIs(err, ErrCompileFailed))
	assert.Check(t, is.Equal(0, eval.programCache.Len()))
}

func TestEvaluatorProgramCacheNegativeSizeUsesDefault(t *testing.T) {
	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{ProgramCacheSize: -1})

	assert.Check(t, is.Equal(DefaultProgramCacheSize, eval.config.ProgramCacheSize))
}

func TestEvaluatorEvaluateBool(t *testing.T) {
	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{Timeout: time.Second})

	match, err := eval.EvaluateBool(context.Background(), "1 == 1", nil)
	assert.NilError(t, err)
	assert.Check(t, match)

	match, err = eval.EvaluateBool(context.Background(), "1 == 2", nil)
	assert.NilError(t, err)
	assert.Check(t, !match)

	_, err = eval.EvaluateBool(context.Background(), "1 + 1", nil)
	assert.Check(t, is.ErrorIs(err, ErrTypeMismatch))
}

func TestEvaluatorEvaluateKeepsErrorAfterDeadline(t *testing.T) {
	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{Timeout: time.Nanosecond}, cel.Variable("payload", cel.DynType))

	_, _, err := eval.Evaluate(context.Background(), `payload["missing"]`, map[string]any{"payload": map[string]any{}})
	assert.Check(t, IsMissingKey(err))
}
