package iputil

import "testing"

func TestClassify(t *testing.T) {
	tests := []struct {
		input string
		want  Status
	}{
		{"8.8.8.8", Public},
		{"2001:4860:4860::8888", Public},
		{"192.168.1.1", Private},
		{"127.0.0.1", Private},
		{"not-an-ip", Invalid},
	}

	for _, test := range tests {
		_, got := Classify(test.input)
		if got != test.want {
			t.Fatalf("Classify(%q) = %v, want %v", test.input, got, test.want)
		}
	}
}
