package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDownloadFileRefusesExistingDestination(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "facture.pdf")
	if err := os.WriteFile(dest, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := downloadFile(context.Background(), "http://127.0.0.1:1", dest, false)
	if err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("erreur = %v, attendu refus avec --force", err)
	}
	if got, err := os.ReadFile(dest); err != nil || string(got) != "original" {
		t.Fatalf("destination modifiée : %q, err=%v", got, err)
	}
}

func TestDownloadFilePreservesExistingDestinationOnFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "indisponible", http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	dir := t.TempDir()
	dest := filepath.Join(dir, "facture.pdf")
	if err := os.WriteFile(dest, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := downloadFile(context.Background(), srv.URL, dest, true); err == nil {
		t.Fatal("téléchargement en erreur accepté")
	}
	if got, err := os.ReadFile(dest); err != nil || string(got) != "original" {
		t.Fatalf("destination modifiée : %q, err=%v", got, err)
	}
	if matches, err := filepath.Glob(filepath.Join(dir, ".yorkhost-invoice-*.tmp")); err != nil || len(matches) != 0 {
		t.Fatalf("fichiers temporaires restants : %v, err=%v", matches, err)
	}
}

func TestDownloadFileReplacesOnlyAfterSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		fmt.Fprint(w, "%PDF-1.7\nnew")
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "facture.pdf")
	if err := os.WriteFile(dest, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := downloadFile(context.Background(), srv.URL, dest, true); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(dest); err != nil || string(got) != "%PDF-1.7\nnew" {
		t.Fatalf("destination = %q, err=%v", got, err)
	}
}

func TestDownloadFileCreatesNewDestination(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "%PDF-1.7\nnew")
	}))
	defer srv.Close()

	dir := t.TempDir()
	dest := filepath.Join(dir, "facture.pdf")
	if err := downloadFile(context.Background(), srv.URL, dest, false); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(dest); err != nil || string(got) != "%PDF-1.7\nnew" {
		t.Fatalf("destination = %q, err=%v", got, err)
	}
	if matches, err := filepath.Glob(filepath.Join(dir, ".yorkhost-invoice-*.tmp")); err != nil || len(matches) != 0 {
		t.Fatalf("fichiers temporaires restants : %v, err=%v", matches, err)
	}
}

func TestCheckWebURL(t *testing.T) {
	for _, u := range []string{
		"https://clients.yorkhost.fr/pay/1", "HTTPS://clients.yorkhost.fr", "https://203.0.113.1:8443/x?y=z#t",
		"http://127.0.0.1:3000/f", "http://localhost/f", "http://[::1]:3000/f",
	} {
		if err := checkWebURL(u); err != nil {
			t.Errorf("%q refusée : %v", u, err)
		}
	}
	for _, u := range []string{
		"", "-a", "-aCalculator", "/etc/passwd", "file:///etc/passwd", "file://srv/share/x.exe",
		`\\srv\share\x.exe`, "//srv/share/x.exe", `C:\Windows\System32\calc.exe`, "smb://srv/share", "ms-msdt:/id",
		"javascript:alert(1)", "https:", "https:///x", "https:x", " https://clients.yorkhost.fr",
		"http://clients.yorkhost.fr/pay/1", "http://127.0.0.1.example.test/", "http://127.0.0.1@example.test/",
	} {
		if err := checkWebURL(u); !errors.Is(err, errUnsafeURL) {
			t.Errorf("%q : erreur = %v, attendu errUnsafeURL", u, err)
		}
	}
}

func TestOpenPDFRefusesOtherExtensions(t *testing.T) {
	t.Setenv("YORKHOST_NO_BROWSER", "1") // ne jamais rien lancer pendant les tests
	for _, f := range []string{"facture.exe", "facture.pdf.desktop", "facture"} {
		if err := openPDF(f); err == nil || !strings.Contains(err.Error(), ".pdf") {
			t.Errorf("%s : erreur = %v, attendu refus", f, err)
		}
	}
	if err := openPDF("facture.PDF"); err == nil || !strings.Contains(err.Error(), "désactivé") {
		t.Errorf("facture.PDF : erreur = %v, attendu passage jusqu'au lancement", err)
	}
}

func TestDownloadRefusesUnsafeURLs(t *testing.T) {
	srv := httptest.NewServer(http.RedirectHandler("http://clients.example.test/f.pdf", http.StatusFound))
	defer srv.Close()
	for _, u := range []string{"http://clients.example.test/f.pdf", "file:///etc/passwd", srv.URL} {
		if err := download(context.Background(), u, &bytes.Buffer{}); !errors.Is(err, errUnsafeURL) {
			t.Errorf("%s : erreur = %v, attendu errUnsafeURL", u, err)
		}
	}
}

// invoiceServer : API qui renvoie des liens pour n'importe quel ID.
func invoiceServer(t *testing.T, paymentURL string) *atomic.Int32 {
	t.Helper()
	hits := new(atomic.Int32)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/file" {
			fmt.Fprint(w, "%PDF-1.7\nnew")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"url": "http://" + r.Host + "/file", "status": "unpaid", "total": 1, "currency": "EUR", "payment_url": paymentURL,
		})
	}))
	t.Cleanup(srv.Close)
	setup(t, true)
	t.Setenv("YORKHOST_API_URL", srv.URL)
	return hits
}

func TestInvoiceRefusesUnsafeIDs(t *testing.T) {
	hits := invoiceServer(t, "")
	root := t.TempDir()
	dir := filepath.Join(root, "compta")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	victim := filepath.Join(root, "victim.pdf")
	if err := os.WriteFile(victim, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"../../../victim", `..\..\..\victim`, "..", "1/2", "", "1.2", "42\n"} {
		for _, args := range [][]string{
			{"invoice", "pdf", id, "--file", dir, "--force"}, {"invoice", "get", id}, {"invoice", "pay", id},
		} {
			if r := run(t, nil, "", args...); r.code != ExitUsage {
				t.Errorf("%q : code %d, attendu %d (%s)", args, r.code, ExitUsage, r.stderr)
			}
		}
	}
	if n := hits.Load(); n != 0 {
		t.Errorf("%d requêtes envoyées malgré un ID invalide", n)
	}
	if got, err := os.ReadFile(victim); err != nil || string(got) != "original" {
		t.Fatalf("fichier hors du dossier modifié : %q, err=%v", got, err)
	}
}

func TestInvoicePDFSavesAndOpens(t *testing.T) {
	invoiceServer(t, "")
	dir := t.TempDir()
	var opened string
	var out, errb bytes.Buffer
	a := &App{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb,
		OpenPDF: func(f string) error { opened = f; return nil }}
	if code := Execute(context.Background(), a, []string{"invoice", "pdf", "4242", "--file", dir, "--open"}); code != 0 {
		t.Fatalf("code %d : %s", code, errb.String())
	}
	dest := filepath.Join(dir, "facture-4242.pdf")
	if got, err := os.ReadFile(dest); err != nil || string(got) != "%PDF-1.7\nnew" {
		t.Fatalf("destination = %q, err=%v", got, err)
	}
	if opened != dest {
		t.Errorf("ouvert = %q, attendu %q", opened, dest)
	}
}

func TestInvoicePayRefusesUnsafeLink(t *testing.T) {
	invoiceServer(t, "file:///etc/passwd")
	t.Setenv("YORKHOST_NO_BROWSER", "1")
	var out, errb bytes.Buffer
	a := &App{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb, OpenBrowser: openBrowser}
	if code := Execute(context.Background(), a, []string{"invoice", "pay", "4242"}); code != 0 {
		t.Fatalf("code %d : %s", code, errb.String())
	}
	if !strings.Contains(errb.String(), "lien refusé") || strings.Contains(errb.String(), "Ouvert") {
		t.Errorf("stderr = %q, attendu un refus du lien", errb.String())
	}
}
