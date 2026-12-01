package issue_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/internal/testify/require"
)

// TestIssue804 is the report from https://github.com/expr-lang/expr/issues/804:
// arithmetic and comparisons on int64/uint64 used to go through int, which
// truncates on GOARCH=386. Plain int operands must keep producing int.
func TestIssue804(t *testing.T) {
	env := map[string]any{
		"val64": int64(math.MaxInt32) + 1, // 2147483648
		"one64": int64(1),
		"wide":  int64(1) << 32, // truncates to 0 as int32
		"u64":   uint64(math.MaxUint32) + 1,
		"oneu":  uint64(1),
		"i":     int(20),
		"j":     int(22),
	}

	tests := []struct {
		expr string
		want any
	}{
		{"val64 + 0", int64(math.MaxInt32) + 1},
		{"val64 + one64", int64(math.MaxInt32) + 2},
		{"val64 - one64", int64(math.MaxInt32)},
		{"val64 * 2", (int64(math.MaxInt32) + 1) * 2},
		{"val64 % 3", (int64(math.MaxInt32) + 1) % 3},
		{"wide + 0", int64(1) << 32},
		{"wide == 0", false},
		{"val64 > 0", true},
		{"u64 + oneu", uint64(math.MaxUint32) + 2},
		{"u64 - oneu", uint64(math.MaxUint32)},
		{"u64 * oneu", uint64(math.MaxUint32) + 1},
		{"u64 % oneu", uint64(0)},
		{"u64 > oneu", true},
		// Plain int operands stay int, including on 64-bit.
		{"i + j", int(42)},
		{"i * j", int(440)},
		{"1 + 2", int(3)},
		{"8 % 3", int(2)},
	}

	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			program, err := expr.Compile(tt.expr, expr.Env(env))
			require.NoError(t, err)

			out, err := expr.Run(program, env)
			require.NoError(t, err)
			require.Equal(t, tt.want, out)
		})
	}
}

// TestIssue804_checkerMatchesRuntime guards the #946 review: the type the
// checker reports is the type the VM actually returns.
func TestIssue804_checkerMatchesRuntime(t *testing.T) {
	env := map[string]any{
		"val64": int64(math.MaxInt32) + 1,
		"one64": int64(1),
		"u64":   uint64(math.MaxUint32) + 1,
		"oneu":  uint64(1),
		"i":     int(20),
		"j":     int(22),
	}

	exprs := []string{
		"val64 + 0",
		"val64 + one64",
		"val64 - one64",
		"val64 * 2",
		"val64 % 3",
		"u64 + oneu",
		"u64 - oneu",
		"u64 * oneu",
		"u64 % oneu",
		"i + j",
		"i * j",
		"1 + 2",
		"8 % 3",
		"val64 > 0",
		"u64 > oneu",
	}

	for _, code := range exprs {
		t.Run(code, func(t *testing.T) {
			program, err := expr.Compile(code, expr.Env(env))
			require.NoError(t, err)

			out, err := expr.Run(program, env)
			require.NoError(t, err)

			got := reflect.TypeOf(out)
			want := program.Node().Type()
			require.Equal(t, want, got, "checker type %v, runtime type %v", want, got)
		})
	}
}
