package proxy

import "testing"

func TestNormalizeTargetDefaultScheme(t *testing.T) {
	cases := map[string]string{
		"ai.nhn.no":              "https://ai.nhn.no",
		"ai.nhn.no/v1":           "https://ai.nhn.no/v1",
		"gpu-box:11434":          "https://gpu-box:11434",
		"10.0.0.5:8000":          "https://10.0.0.5:8000",
		"localhost:11434":        "http://localhost:11434",
		"localhost":              "http://localhost",
		"ollama.localhost:11434": "http://ollama.localhost:11434",
		"127.0.0.1:11434":        "http://127.0.0.1:11434",
		"[::1]:11434":            "http://[::1]:11434",
		"http://ai.nhn.no":       "http://ai.nhn.no",
		"https://localhost:8443": "https://localhost:8443",
	}
	for in, want := range cases {
		got, err := normalizeTarget(in)
		if err != nil {
			t.Fatalf("normalizeTarget(%q): %v", in, err)
		}
		if got.String() != want {
			t.Errorf("normalizeTarget(%q) = %q, want %q", in, got, want)
		}
	}
}
