package functions_test

import (
	"testing"

	"github.com/spacecafe/miniplate/pkg/functions"
	"github.com/stretchr/testify/assert"
)

func TestCollectionFuncs_SliceTrimSpace(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input any
		want  []string
	}{
		{"Nil slice", []any(nil), []string{}},
		{"Empty slice", []any{}, []string{}},
		{"Already trimmed", []any{"a", "b"}, []string{"a", "b"}},
		{"Leading and trailing spaces", []any{"  a", "b  ", " c "}, []string{"a", "b", "c"}},
		{"Tabs and newlines", []any{"\ta\n", "\r\nb\t"}, []string{"a", "b"}},
		{"Inner whitespace kept", []any{" a b "}, []string{"a b"}},
		{"Whitespace-only element", []any{"   "}, []string{""}},
		{"Non-string values", []any{42, 3.5, true}, []string{"42", "3.5", "true"}},
		{"Nil element", []any{nil}, []string{""}},
		{"Mixed values", []any{" x ", 1, nil}, []string{"x", "1", ""}},
		{"String slice", []string{" a ", "b\t"}, []string{"a", "b"}},
		{"Int slice", []int{1, 2}, []string{"1", "2"}},
		{"Array", [2]string{" a", "b "}, []string{"a", "b"}},
		{"Scalar string wraps into one element", "  solo  ", []string{"solo"}},
		{"Scalar int wraps into one element", 7, []string{"7"}},
		{"Untyped nil", nil, []string{}},
		{"Nested slice is not flattened", []any{[]string{" a ", "b"}}, []string{"[ a  b]"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := functions.CollectionFuncs{}.SliceTrimSpace(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}
