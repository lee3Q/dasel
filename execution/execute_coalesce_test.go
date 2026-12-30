package execution_test

import (
	"context"
	"errors"
	"testing"

	"github.com/tomwright/dasel/v3/execution"
	"github.com/tomwright/dasel/v3/model"
	"github.com/tomwright/dasel/v3/model/orderedmap"
)

func TestCoalesce(t *testing.T) {
	for _, selector := range []string{`(1 / 0) ?? 42`, `(5 % 0) ?? 42`} {
		t.Run(selector, func(t *testing.T) {
			_, err := execution.ExecuteSelector(context.Background(), selector, model.NewNullValue(), execution.NewOptions())
			if !errors.Is(err, model.ErrDivisionByZero) {
				t.Fatalf("expected %v, got %v", model.ErrDivisionByZero, err)
			}
		})
	}

	t.Run("fallback on invalid argument type", testCase{
		s:   `first(1) ?? 42`,
		out: model.NewIntValue(42),
	}.run)

	t.Run("fallback on incompatible types", testCase{
		s:   `(1 / "x") ?? 42`,
		out: model.NewIntValue(42),
	}.run)

	t.Run("first non-null", testCase{
		inFn: func() *model.Value {
			return model.NewValue(orderedmap.NewMap().Set("a", "hello"))
		},
		s:   `a ?? "default"`,
		out: model.NewStringValue("hello"),
	}.run)

	t.Run("fallback on missing", testCase{
		inFn: func() *model.Value {
			return model.NewValue(orderedmap.NewMap().Set("a", "hello"))
		},
		s:   `b ?? "default"`,
		out: model.NewStringValue("default"),
	}.run)

	t.Run("chained coalesce", testCase{
		inFn: func() *model.Value {
			return model.NewValue(orderedmap.NewMap().Set("c", "found"))
		},
		s:   `a ?? b ?? c ?? "none"`,
		out: model.NewStringValue("found"),
	}.run)
}
