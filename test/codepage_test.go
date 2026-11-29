package gitpicker_test

// Tests for the code page the console reads the output with.

import (
	"testing"

	"github.com/ScottYates/GitPicker/gitpicker"
)

func TestTheCodePageIsPutBack(t *testing.T) {
	before := gitpicker.OutputCodePage()

	restore := gitpicker.SetOutputCodePage()
	restore()

	after := gitpicker.OutputCodePage()
	if before != after {
		t.Fatalf("the code page: got %d, want %d", after, before)
	}
}

func TestTheCodePageIsPutBackWhenItIsNotUsed(t *testing.T) {
	// Putting the code page back twice must not change anything, because
	// the picker may be left and started again in the same console.
	restore := gitpicker.SetOutputCodePage()
	before := gitpicker.OutputCodePage()
	restore()
	restore()

	if after := gitpicker.OutputCodePage(); after != before {
		t.Fatalf("the code page: got %d, want %d", after, before)
	}
}
