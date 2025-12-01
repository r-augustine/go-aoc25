package d1

import (
	"os"
	"testing"
)

func TestCrackSafe(t *testing.T) {
	r, err := os.Open("test.txt")
	if err != nil {
		panic(err)
	}

	pass := crackSafe(r, 100)

	if pass != 3 {
		t.Errorf("expected=%d, got=%d", 3, pass)
	}
}
