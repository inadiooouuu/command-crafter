package editor

import (
	"strings"
	"testing"

	"github.com/inadiooouuu/command-crafter/internal/domain"
)

func TestParseSteps(t *testing.T) {
	input := "# header\n\necho one\n  echo two  \n# skip\n"

	steps, err := ParseSteps(strings.NewReader(input), domain.SequenceCommand)
	if err != nil {
		t.Fatalf("sequence parse failed: %v", err)
	}
	if len(steps) != 2 || steps[0] != "echo one" || steps[1] != "echo two" {
		t.Fatalf("sequence steps = %v, want [echo one, echo two]", steps)
	}

	if _, err := ParseSteps(strings.NewReader(input), domain.ShellCommand); err == nil {
		t.Fatalf("expected multi-line shell command to fail")
	}

	steps, err = ParseSteps(strings.NewReader("# only comments\n"), domain.SequenceCommand)
	if err != nil || len(steps) != 0 {
		t.Fatalf("comment-only parse = %v, %v; want empty, nil", steps, err)
	}
}
