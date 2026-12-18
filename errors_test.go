package celx

import (
	"context"
	"errors"
	"testing"
	"time"

	"cel.dev/cel-go/cel"
	"gotest.tools/v3/assert"
)

func TestIsMissingKey(t *testing.T) {
	env, err := NewEnv(EnvConfig{}, cel.Variable("payload", cel.DynType))
	assert.NilError(t, err)

	eval := NewEvaluator(env, EvalConfig{Timeout: time.Second})

	_, _, err = eval.Evaluate(context.Background(), `payload["missing"]`, map[string]any{"payload": map[string]any{"present": "x"}})
	assert.Assert(t, err != nil)
	assert.Check(t, IsMissingKey(err))

	assert.Check(t, !IsMissingKey(nil))
	assert.Check(t, !IsMissingKey(errors.New("other failure")))
}
