package shortcode

import "testing"

func TestGenerate(t *testing.T) {
	tests := []struct {
		name   string
		length int
	}{
		{name: "six", length: 6},
		{name: "eight", length: 8},
		{name: "twelve", length: 12},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Generate(tt.length)
			if err != nil {
				t.Fatalf("Generate(%d) err = %v, want nil", tt.length, err)
			}

			if len(got) != tt.length {
				t.Fatalf("Generate(%d) len = %d, want %d", tt.length, len(got), tt.length)
			}

			for _, c := range got {
				if !contains([]byte(alphabet), byte(c)) {
					t.Errorf("Generate(%d) contains invalid char %c", tt.length, c)
				}
			}
		})
	}
}

func TestGenerateUniqueness(t *testing.T) {
	codes := make(map[string]bool)

	for i := 0; i < 200; i++ {
		code, err := Generate(6)
		if err != nil {
			t.Fatalf("Generate failed: %v", err)
		}
		if codes[code] {
			t.Fatalf("duplicate code generated: %s", code)
		}
		codes[code] = true
	}
}

func contains(arr []byte, b byte) bool {
	for _, v := range arr {
		if v == b {
			return true
		}
	}
	return false
}
