package celx

import (
	"testing"

	"cel.dev/cel-go/common/types"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func TestBoolResult(t *testing.T) {
	got, err := BoolResult(types.True)
	assert.NilError(t, err)
	assert.Check(t, got)

	got, err = BoolResult(types.False)
	assert.NilError(t, err)
	assert.Check(t, !got)

	_, err = BoolResult(nil)
	assert.Check(t, is.ErrorIs(err, ErrNilOutput))

	_, err = BoolResult(types.Int(1))
	assert.Check(t, is.ErrorIs(err, ErrTypeMismatch))
}

func TestToJSON(t *testing.T) {
	got, err := ToJSON(nil)
	assert.NilError(t, err)
	assert.Check(t, is.Nil(got))

	got, err = ToJSON(types.String("x"))
	assert.NilError(t, err)
	assert.Check(t, is.Equal("x", got))

	got, err = ToJSON(types.DefaultTypeAdapter.NativeToValue([]any{"a", "b"}))
	assert.NilError(t, err)
	assert.Check(t, is.DeepEqual([]any{"a", "b"}, got))
}

func TestToJSONMap(t *testing.T) {
	got, err := ToJSONMap(nil)
	assert.NilError(t, err)
	assert.Check(t, is.DeepEqual(map[string]any{}, got))

	got, err = ToJSONMap(types.DefaultTypeAdapter.NativeToValue(map[string]any{"a": "b"}))
	assert.NilError(t, err)
	assert.Check(t, is.DeepEqual(map[string]any{"a": "b"}, got))

	_, err = ToJSONMap(types.String("x"))
	assert.Check(t, is.ErrorIs(err, ErrJSONMapExpected))
}
