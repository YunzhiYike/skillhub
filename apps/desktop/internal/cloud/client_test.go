package cloud

import "testing"

func TestValidURLCustomServer(t *testing.T) {
	for _, raw := range []string{DefaultURL, DefaultURL + "/", "https://skills.example.com", "http://192.0.2.10:8080", "http://localhost:8080"} {
		if err := ValidURL(raw); err != nil {
			t.Errorf("valid address %q: %v", raw, err)
		}
	}
	for _, raw := range []string{"", "http://", "http://skills.example.com:invalid", "http://user:pass@skills.example.com", DefaultURL + "?token=value", "https://skills.example.com#fragment", "ftp://skills.example.com"} {
		if err := ValidURL(raw); err == nil {
			t.Errorf("invalid address accepted: %q", raw)
		}
	}
}
