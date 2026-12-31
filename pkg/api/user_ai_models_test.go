package api

import (
	"net/netip"
	"testing"
)

func TestUserAIModelPublicEndpoints(t *testing.T) {
	for _, endpoint := range []string{
		"https://api.deepseek.com/v1/",
		"https://dashscope.aliyuncs.com/compatible-mode/v1",
	} {
		if !validAIModelURL(endpoint) {
			t.Errorf("rejected %s", endpoint)
		}
	}
	for _, endpoint := range []string{
		"http://api.example.com", "https://api.example.com:8443",
		"https://user:pass@api.example.com", "https://api.example.com/?key=secret", "https://api.example.com/#fragment",
		"https://localhost", "https://router.local", "https://127.0.0.1", "https://192.168.0.8",
		"https://169.254.169.254", "https://[::ffff:127.0.0.1]",
	} {
		if validAIModelURL(endpoint) {
			t.Errorf("accepted %s", endpoint)
		}
	}
	for _, address := range []string{"100.100.100.200", "198.18.1.1", "64:ff9b::7f00:1", "fc00::1"} {
		if isPublicAIModelAddress(netip.MustParseAddr(address)) {
			t.Errorf("accepted address %s", address)
		}
	}
}
