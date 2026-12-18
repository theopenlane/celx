package celx

import (
	"context"
	"fmt"
	"testing"
	"time"

	"cel.dev/cel-go/cel"
	celtypes "cel.dev/cel-go/common/types"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func TestParagraphs(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "already has newlines is unchanged",
			input: "### Impact\n\nSQL Injection can occur when:\n\n1. The non-default simple protocol is used.",
			want:  "### Impact\n\nSQL Injection can occur when:\n\n1. The non-default simple protocol is used.",
		},
		{
			name:  "multiple separators normalized",
			input: "A Git repository can be crafted in a dangerous way.     Update Instructions:     Run `sudo pro fix CVE-2025-27614` to fix the vulnerability.",
			want:  "A Git repository can be crafted in a dangerous way.\n\nUpdate Instructions:\n\nRun `sudo pro fix CVE-2025-27614` to fix the vulnerability.",
		},
		{
			name:  "leading and trailing whitespace trimmed",
			input: "   Some description.     More details.   ",
			want:  "Some description.\n\nMore details.",
		},
		{
			name:  "double space is not a separator",
			input: "Sentence one.  Sentence two.",
			want:  "Sentence one.  Sentence two.",
		},
		{
			name:  "triple space is a separator",
			input: "Section one.   Section two.",
			want:  "Section one.\n\nSection two.",
		},
		{
			name:  "empty string is unchanged",
			input: "",
			want:  "",
		},
		{
			name:  "plain text with no formatting is unchanged",
			input: "Plain description with no formatting.",
			want:  "Plain description with no formatting.",
		},
		{
			name:  "existing newline short-circuits separator normalization",
			input: "First line.\nSecond line.     Not normalized.",
			want:  "First line.\nSecond line.     Not normalized.",
		},
	}

	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{}, cel.Variable("s", cel.StringType))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, _, err := eval.Evaluate(context.Background(), "paragraphs(s)", map[string]any{"s": tt.input})
			assert.Check(t, err)
			assert.Check(t, is.Equal(tt.want, out.Value()))
		})
	}
}

func TestParagraphsNull(t *testing.T) {
	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{}, cel.Variable("s", cel.DynType))

	out, _, err := eval.Evaluate(context.Background(), "paragraphs(s)", map[string]any{"s": nil})
	assert.Check(t, err)
	assert.Check(t, is.Equal("", out.Value()))
}

func TestMerge(t *testing.T) {
	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{Timeout: time.Second}, cel.Variable("payload", cel.DynType))

	out, err := eval.EvaluateJSONMap(context.Background(), `merge(payload, {"status": "DRAFT", "approver_group_name": "Admins"})`, map[string]any{
		"payload": map[string]any{"name": "policy", "status": "PUBLISHED"},
	})
	assert.NilError(t, err)
	assert.Check(t, is.DeepEqual(map[string]any{"name": "policy", "status": "DRAFT", "approver_group_name": "Admins"}, out))

	out, err = eval.EvaluateJSONMap(context.Background(), `merge(payload, {"status": "DRAFT"})`, map[string]any{"payload": nil})
	assert.NilError(t, err)
	assert.Check(t, is.DeepEqual(map[string]any{"status": "DRAFT"}, out))
}

func TestIndexBy(t *testing.T) {
	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{Timeout: time.Second}, cel.Variable("items", cel.ListType(cel.DynType)))

	out, err := eval.EvaluateJSONMap(context.Background(), `indexBy(items, "id")`, map[string]any{
		"items": []any{
			map[string]any{"id": "a", "name": "first"},
			map[string]any{"name": "no id"},
			map[string]any{"id": 3, "name": "numeric id"},
			map[string]any{"id": "b", "name": "second"},
		},
	})
	assert.NilError(t, err)
	assert.Check(t, is.DeepEqual(map[string]any{
		"a": map[string]any{"id": "a", "name": "first"},
		"b": map[string]any{"id": "b", "name": "second"},
	}, out))
}

func TestIndexByBindingRejectsBadArguments(t *testing.T) {
	assert.Check(t, celtypes.IsError(indexByBinding(celtypes.NewDynamicList(celtypes.DefaultTypeAdapter, []any{}), celtypes.Int(1))))
	assert.Check(t, celtypes.IsError(indexByBinding(celtypes.Int(1), celtypes.String("id"))))
}

func TestMapFunctionsPreserveTypes(t *testing.T) {
	eval := newTestEvaluator(t, EnvConfig{}, EvalConfig{Timeout: time.Second}, cel.Variable("payload", cel.DynType))

	vars := map[string]any{
		"payload": map[string]any{
			"key":    "a",
			"id":     147884153,
			"big":    int64(9007199254740993),
			"seenAt": time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, result := range []string{`merge(payload, {"status": "DRAFT"})`, `indexBy([payload], "key").a`} {
		for _, check := range []string{`string(%s.id) == "147884153"`, `%s.big == 9007199254740993`, `%s.seenAt == timestamp("2026-01-02T00:00:00Z")`} {
			expression := fmt.Sprintf(check, result)

			t.Run(expression, func(t *testing.T) {
				match, err := eval.EvaluateBool(context.Background(), expression, vars)
				assert.NilError(t, err)
				assert.Check(t, match)
			})
		}
	}
}

func TestMergeRejectsNonMap(t *testing.T) {
	assert.Check(t, celtypes.IsError(mergeBinding(celtypes.Int(1), celtypes.NullValue)))
	assert.Check(t, celtypes.IsError(mergeBinding(celtypes.NullValue, celtypes.Int(1))))
}
