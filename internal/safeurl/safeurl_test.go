package safeurl

import (
	"errors"
	"testing"
)

func TestCheck(t *testing.T) {
	for _, u := range []string{
		"https://clients.yorkhost.fr/pay/1", "HTTPS://clients.yorkhost.fr", "https://203.0.113.1:8443/x?y=z#t",
		"http://127.0.0.1:3000/f", "http://localhost/f", "http://[::1]:3000/f",
	} {
		if err := Check(u); err != nil {
			t.Errorf("%q refusée : %v", u, err)
		}
	}
	for _, u := range []string{
		"", "-a", "-aCalculator", "/etc/passwd", "file:///etc/passwd", "file://srv/share/x.exe",
		`\\srv\share\x.exe`, "//srv/share/x.exe", `C:\Windows\System32\calc.exe`, "smb://srv/share", "ms-msdt:/id",
		"javascript:alert(1)", "https:", "https:///x", "https:x", " https://clients.yorkhost.fr",
		"http://clients.yorkhost.fr/pay/1", "http://127.0.0.1.example.test/", "http://127.0.0.1@example.test/",
	} {
		if err := Check(u); !errors.Is(err, ErrUnsafe) {
			t.Errorf("%q : erreur = %v, attendu ErrUnsafe", u, err)
		}
	}
}
