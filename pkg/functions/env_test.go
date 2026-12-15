package functions_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spacecafe/miniplate/pkg/functions"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The tests in this file use t.Setenv, which modifies process-wide state.
// Go forbids combining t.Setenv with t.Parallel, so these tests run serially.

func TestEnvFuncs_MustGetenvSlice(t *testing.T) {
	tests := []struct {
		name string
		env  *string // nil means the variable is unset
		sep  string
		def  []string
		want []string
	}{
		{"Comma separated", ptr("a,b,c"), ",", nil, []string{"a", "b", "c"}},
		{"Trims each element", ptr(" a , b ,c "), ",", nil, []string{"a", "b", "c"}},
		{"Single element", ptr("only"), ",", nil, []string{"only"}},
		{"Multi-char separator", ptr("a::b::c"), "::", nil, []string{"a", "b", "c"}},
		{"Separator not present", ptr("a;b"), ",", nil, []string{"a;b"}},
		{"Trailing separator keeps empty element", ptr("a,b,"), ",", nil, []string{"a", "b", ""}},
		{"Empty value", ptr(""), ",", nil, []string{}},
		{"Whitespace-only value", ptr("   "), ",", nil, []string{}},
		{"Multi-byte runes", ptr("ä,ö,ü"), ",", nil, []string{"ä", "ö", "ü"}},
		{"Empty separator splits runes", ptr("abc"), "", nil, []string{"a", "b", "c"}},
		{"Set value wins over default", ptr("a,b"), ",", []string{"x,y"}, []string{"a", "b"}},
		{"Unset uses default", nil, ",", []string{"x, y"}, []string{"x", "y"}},
		{"Unset uses only first default", nil, ",", []string{"x", "y,z"}, []string{"x"}},
		{"Unset with empty default", nil, ",", []string{""}, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := "MINIPLATE_TEST_SLICE"
			setOrUnset(t, key, tt.env)

			got, err := functions.EnvFuncs{}.MustGetenvSlice(key, tt.sep, tt.def...)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestEnvFuncs_MustGetenvSlice_Unset(t *testing.T) {
	key := "MINIPLATE_TEST_SLICE"
	setOrUnset(t, key, nil)

	got, err := functions.EnvFuncs{}.MustGetenvSlice(key, ",")
	require.ErrorIs(t, err, functions.ErrInvalidArgument)
	assert.Nil(t, got)
}

func TestEnvFuncs_MustGetenvSlice_File(t *testing.T) {
	key := "MINIPLATE_TEST_SLICE"
	setOrUnset(t, key, nil)

	path := filepath.Join(t.TempDir(), "secret")
	require.NoError(t, os.WriteFile(path, []byte("a\nb\n c \n"), 0o600))
	t.Setenv(key+"_FILE", path)

	got, err := functions.EnvFuncs{}.MustGetenvSlice(key, "\n")
	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b", "c"}, got)
}

func TestEnvFuncs_MustGetenvSlice_FileMissing(t *testing.T) {
	key := "MINIPLATE_TEST_SLICE"
	setOrUnset(t, key, nil)
	t.Setenv(key+"_FILE", filepath.Join(t.TempDir(), "does-not-exist"))

	got, err := functions.EnvFuncs{}.MustGetenvSlice(key, ",", "x,y")
	require.ErrorIs(t, err, functions.ErrInvalidArgument)
	assert.Nil(t, got)
}

func TestEnvFuncs_GetenvSlice(t *testing.T) {
	tests := []struct {
		name string
		env  *string
		def  []string
		want []string
	}{
		{"Set value", ptr("a, b"), nil, []string{"a", "b"}},
		{"Unset uses default", nil, []string{"x,y"}, []string{"x", "y"}},
		{"Unset without default", nil, nil, []string{}},
		{"Empty value", ptr(""), nil, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := "MINIPLATE_TEST_SLICE"
			setOrUnset(t, key, tt.env)

			got := functions.EnvFuncs{}.GetenvSlice(key, ",", tt.def...)
			assert.Equal(t, tt.want, got)
		})
	}
}

// setOrUnset sets key to *val, or unsets it when val is nil. Both the key and
// its _FILE variant are restored when the test ends.
func setOrUnset(t *testing.T, key string, val *string) {
	t.Helper()

	// t.Setenv registers the cleanup that restores the original value, so
	// call it first even when the goal is to unset the variable.
	t.Setenv(key, "")
	t.Setenv(key+"_FILE", "")
	require.NoError(t, os.Unsetenv(key+"_FILE"))

	if val == nil {
		require.NoError(t, os.Unsetenv(key))

		return
	}

	t.Setenv(key, *val)
}

func ptr(s string) *string { return &s }
