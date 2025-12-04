package d1

import (
	"os"
	"testing"
)

func TestCrackSafe(t *testing.T) {
	tests := []struct {
		filename string
		expected int
	}{
		{"test.txt", 6},
		{"input.txt", 6530},
	}

	for _, tt := range tests {
		testPass(t, tt.filename, tt.expected)

	}
}

func testPass(t *testing.T, file string, expected int) {
	r, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}

	defer r.Close()

	pass := crackSafe(r)

	if pass != expected {
		t.Errorf("%s expected=%d, got=%d", file, expected, pass)
	}
}
