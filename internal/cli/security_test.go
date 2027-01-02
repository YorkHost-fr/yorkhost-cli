package cli

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/YorkHost-fr/yorkhost-cli/internal/config"
)

func TestSSHDest(t *testing.T) {
	for _, v := range [][2]string{
		{"root", "203.0.113.10"}, {"debian", "2001:db8::1"}, {"root", "::1"}, {"Administrator", "203.0.113.10"},
		{"sbxabcdefghijkl", "yorkhost.sh"}, {"web_user-1.x", "vps-1.example.test"},
	} {
		if got, err := sshDest(v[0], v[1]); err != nil || got != v[0]+"@"+v[1] {
			t.Errorf("%q = %q, %v", v, got, err)
		}
	}
	for _, v := range [][2]string{
		{"-oProxyCommand=id;#", "203.0.113.10"}, {"-l", "h"}, {"", "h"}, {"root", ""}, {"root", "-oProxyCommand=id"},
		{"root", "h -oProxyCommand=id"}, {"ro ot", "h"}, {"root\n", "h"}, {"root", "h\n"}, {"a@-b", "h"}, {"root", "a@b"},
	} {
		if got, err := sshDest(v[0], v[1]); err == nil {
			t.Errorf("%q accepté : %q", v, got)
		}
	}
}

func TestSSHTarget(t *testing.T) {
	for in, want := range map[string]string{
		"ssh sbxabcdefghijkl@yorkhost.sh": "sbxabcdefghijkl@yorkhost.sh",
		"sbxabcdefghijkl@yorkhost.sh":     "sbxabcdefghijkl@yorkhost.sh",
		"":                                "sbxabcdefghijkl@yorkhost.sh",
	} {
		if got, err := sshTarget(map[string]any{"id": "sbxabcdefghijkl", "ssh": in}); err != nil || got != want {
			t.Errorf("%q = %q, %v", in, got, err)
		}
	}
	for _, sb := range []map[string]any{
		{"ssh": "ssh -oProxyCommand=id"}, {"ssh": "-oProxyCommand=id x@h"}, {"id": "-oProxyCommand=id"}, {"ssh": "yorkhost.sh"},
	} {
		if got, err := sshTarget(sb); err == nil {
			t.Errorf("%v accepté : %q", sb, got)
		}
	}
}

func TestSSHCommandsRefuseInjectedTarget(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"sbxabcdefghijkl","status":"running","ssh":"ssh -oProxyCommand=id","username":"-oProxyCommand=id","ips":["203.0.113.10"]}`))
	}))
	defer srv.Close()
	setup(t, true)
	t.Setenv("YORKHOST_API_URL", srv.URL)
	t.Setenv("PATH", t.TempDir()) // aucun ssh : rien ne peut être lancé
	for _, args := range [][]string{
		{"vps", "ssh", "12", "--", "uptime"}, {"sandbox", "ssh", "sbxabcdefghijkl", "--", "uptime"},
	} {
		if r := run(t, nil, "", args...); r.code == 0 || !strings.Contains(r.stderr, "destination SSH refusée") {
			t.Errorf("%q : code %d, %s", args, r.code, r.stderr)
		}
	}
	if r := run(t, nil, "", "vps", "ssh", "12", "--user=-oProxyCommand=id"); r.code != ExitUsage {
		t.Errorf("--user : code %d, %s", r.code, r.stderr)
	}
}

func TestAPIURLMustBeHTTPS(t *testing.T) {
	const bad = "http://api.example.test"
	refused := func(name string, r result) {
		t.Helper()
		if r.code == 0 || !strings.Contains(r.stderr, "https://") {
			t.Errorf("%s : code %d, %s", name, r.code, r.stderr)
		}
	}
	setup(t, true)
	refused("--api-url", run(t, nil, "", "--api-url", bad, "service", "list"))
	t.Setenv("YORKHOST_API_URL", bad)
	refused("YORKHOST_API_URL", run(t, nil, "", "service", "list"))
	t.Setenv("YORKHOST_API_URL", "")
	refused("config set", run(t, nil, "", "config", "set", "api_url", bad))

	// Profil déjà enregistré en http:// : refusé à l'envoi, mais réparable.
	f, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	f.Ensure("default").APIURL = bad
	if err := f.Save(); err != nil {
		t.Fatal(err)
	}
	refused("profil", run(t, nil, "", "service", "list"))
	refused("mcp", run(t, nil, "", "mcp"))
	refused("login", run(t, nil, testKey+"\n", "login", "--with-token"))
	if r := run(t, nil, "", "config", "set", "api_url", "https://api.example.test"); r.code != 0 {
		t.Errorf("réparation : code %d, %s", r.code, r.stderr)
	}
}

func TestAPIRedirectToHTTPIsRefused(t *testing.T) {
	srv := httptest.NewServer(http.RedirectHandler("http://api.example.test/", http.StatusTemporaryRedirect))
	defer srv.Close()
	setup(t, true)
	t.Setenv("YORKHOST_API_URL", srv.URL)
	if r := run(t, nil, "", "service", "list"); r.code == 0 || !strings.Contains(r.stderr, "https://") {
		t.Errorf("code %d, %s", r.code, r.stderr)
	}
}
