package executor

import "testing"

func TestSubstitute(t *testing.T) {
	got := substitute([]string{"cp $1 {{templates}}/x $2", "echo {{config}}"}, []string{"a", "b"}, "/cfg")
	want := []string{"cp a /cfg/templates/x b", "echo /cfg"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("substitute[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
