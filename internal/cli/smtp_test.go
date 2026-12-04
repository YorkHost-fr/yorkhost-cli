package cli

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/YorkHost-fr/yorkhost-cli/internal/api"
)

func TestSMTPStatus(t *testing.T) {
	f := setup(t, true)

	r := run(t, f, "", "smtp", "status", "203.0.113.10")
	if r.code != 0 {
		t.Fatalf("status : code %d %s", r.code, r.stderr)
	}
	for _, want := range []string{"ouvert", "mail.exemple.fr", "non listée", "exemple.fr", "200", "Compte éligible"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("%q absent de :\n%s", want, r.stdout)
		}
	}
	if !strings.Contains(r.stderr, "yorkhost smtp disable 203.0.113.10") {
		t.Errorf("conseil absent : %s", r.stderr)
	}
	if c := f.find("GET", "/client/v1/antiddos/rules/smtp-outbound"); len(c) != 1 || c[0].Query != "ip=203.0.113.10" {
		t.Errorf("requête : %+v", c)
	}

	// -o json : réponse de l'API telle quelle.
	r = run(t, f, "", "smtp", "status", "203.0.113.10", "-o", "json")
	var st map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &st); err != nil || st["optin"] == nil || st["dnsbl_configured"] != true {
		t.Fatalf("json = %s (%v)", r.stdout, err)
	}

	// Fermé automatiquement : motif traduit (motif du serveur en anglais).
	r = run(t, f, "", "smtp", "status", "203.0.113.11")
	if r.code != 0 || !strings.Contains(r.stdout, "fermé automatiquement") || !strings.Contains(r.stdout, "listée par Spamhaus") {
		t.Errorf("révoqué : code %d\n%s", r.code, r.stdout)
	}

	// Jamais demandé, Spamhaus non configuré, éligibilité illisible.
	r = run(t, f, "", "smtp", "status", "203.0.113.12")
	if r.code != 0 || !strings.Contains(r.stdout, "fermé (par défaut)") || !strings.Contains(r.stdout, "inconnu") ||
		!strings.Contains(r.stderr, "Spamhaus") || !strings.Contains(r.stderr, "yorkhost smtp enable 203.0.113.12") {
		t.Errorf("jamais demandé : code %d\n%s\n%s", r.code, r.stdout, r.stderr)
	}

	// IP hors du compte : message français, code, conseil, code de sortie 3.
	r = run(t, f, "", "smtp", "status", "198.51.100.1")
	if r.code != ExitAuth || !strings.Contains(r.stderr, "n'est pas celle d'un VPS") || !strings.Contains(r.stderr, "ip_not_owned") || !strings.Contains(r.stderr, "rules list") {
		t.Errorf("IP hors du compte : code %d %s", r.code, r.stderr)
	}
	if r := run(t, f, "", "smtp", "status"); r.code != ExitUsage {
		t.Errorf("sans IP : code %d", r.code)
	}
}

func TestSMTPEnable(t *testing.T) {
	f := setup(t, true)
	base := []string{"smtp", "enable", "203.0.113.10", "--usage", "Postfix pour les mails du site", "--daily-volume", "200", "--domain", "exemple.fr"}

	// Sans --accept-terms ni terminal : erreur d'usage qui cite la clause, rien n'est envoyé.
	r := run(t, f, "", base...)
	if r.code != ExitUsage || !strings.Contains(r.stderr, "--accept-terms") || !strings.Contains(r.stderr, "clause mail des CGV") {
		t.Errorf("sans --accept-terms : code %d %s", r.code, r.stderr)
	}
	// --yes n'accepte pas la clause.
	if r := run(t, f, "", append(base, "--yes")...); r.code != ExitUsage {
		t.Errorf("--yes sans --accept-terms : code %d", r.code)
	}
	// Champs manquants.
	if r := run(t, f, "", "smtp", "enable", "203.0.113.10", "--accept-terms"); r.code != ExitUsage || !strings.Contains(r.stderr, "--usage, --daily-volume, --domain") {
		t.Errorf("champs manquants : code %d %s", r.code, r.stderr)
	}
	if r := run(t, f, "", "smtp", "enable", "203.0.113.10", "--usage", "Postfix pour les mails du site", "--daily-volume", "0", "--domain", "exemple.fr", "--accept-terms"); r.code != ExitUsage {
		t.Errorf("--daily-volume 0 : code %d", r.code)
	}
	if n := len(f.find("POST", "/client/v1/antiddos/rules/smtp-outbound")); n != 0 {
		t.Fatalf("%d ouverture(s) envoyée(s) sans formulaire complet", n)
	}

	// Ouverture.
	r = run(t, f, "", append(base, "--accept-terms")...)
	if r.code != 0 || !strings.Contains(r.stdout, "203.0.113.10") || !strings.Contains(r.stdout, "mail.exemple.fr") {
		t.Fatalf("enable : code %d %s %s", r.code, r.stdout, r.stderr)
	}
	c := f.find("POST", "/client/v1/antiddos/rules/smtp-outbound")
	if len(c) != 1 {
		t.Fatalf("enable : %+v", c)
	}
	b, _ := json.Marshal(c[0].Body)
	if string(b) != `{"accept_terms":true,"daily_volume":200,"ip":"203.0.113.10","sending_domain":"exemple.fr","usage":"Postfix pour les mails du site"}` {
		t.Errorf("corps envoyé : %s", b)
	}
	// -o json : réponse brute.
	r = run(t, f, "", append(base, "--accept-terms", "-o", "json")...)
	var res map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &res); err != nil || res["backend"] != "netops" || res["checks"] == nil {
		t.Errorf("json = %s (%v)", r.stdout, err)
	}

	// Refus NetOps en français : message du serveur gardé (plus précis), conseil.
	r = run(t, f, "", "smtp", "enable", "203.0.113.11", "--usage", "Postfix pour les mails du site", "--daily-volume", "200", "--domain", "exemple.fr", "--accept-terms")
	if r.code != ExitUsage || !strings.Contains(r.stderr, "Aucun reverse DNS (PTR) n'est configuré pour 203.0.113.11") ||
		!strings.Contains(r.stderr, "smtp_rdns_missing") || !strings.Contains(r.stderr, "/rdns/203.0.113.11") {
		t.Errorf("refus rDNS : code %d %s", r.code, r.stderr)
	}
	// Refus de l'API en anglais : traduit.
	r = run(t, f, "", "smtp", "enable", "203.0.113.12", "--usage", "Postfix pour les mails du site", "--daily-volume", "200", "--domain", "exemple.fr", "--accept-terms")
	if r.code != ExitUnavailable || !strings.Contains(r.stderr, "momentanément indisponible") || strings.Contains(r.stderr, "Eligibility") {
		t.Errorf("vérification indisponible : code %d %s", r.code, r.stderr)
	}
}

func TestSMTPEnableInteractiveTerms(t *testing.T) {
	f := setup(t, true)
	yes := true
	args := []string{"smtp", "enable", "203.0.113.10", "--usage", "Postfix pour les mails du site", "--daily-volume", "200", "--domain", "exemple.fr"}
	run2 := func(stdin string) result {
		var out, errb strings.Builder
		a := &App{Stdin: strings.NewReader(stdin), Stdout: &out, Stderr: &errb, Interactive: &yes}
		return result{out.String(), errb.String(), Execute(t.Context(), a, args)}
	}
	if r := run2("n\n"); r.code != ExitAborted || len(f.find("POST", "/client/v1/antiddos/rules/smtp-outbound")) != 0 {
		t.Fatalf("clause refusée : code %d", r.code)
	}
	if r := run2("o\n"); r.code != 0 {
		t.Fatalf("clause acceptée : code %d", r.code)
	}
	if c := f.find("POST", "/client/v1/antiddos/rules/smtp-outbound"); len(c) != 1 || c[0].Body["accept_terms"] != true {
		t.Errorf("ouverture après acceptation : %+v", c)
	}
}

func TestSMTPDisable(t *testing.T) {
	f := setup(t, true)

	// Confirmation obligatoire (non interactif sans --yes).
	r := run(t, f, "", "smtp", "disable", "203.0.113.10")
	if r.code != ExitAborted || !strings.Contains(r.stderr, "--yes") {
		t.Fatalf("disable sans --yes : code %d %s", r.code, r.stderr)
	}
	if len(f.find("DELETE", "/client/v1/antiddos/rules/smtp-outbound")) != 0 {
		t.Fatal("fermeture envoyée sans confirmation")
	}
	r = run(t, f, "", "smtp", "disable", "203.0.113.10", "--yes")
	if r.code != 0 || !strings.Contains(r.stdout, "refermé") {
		t.Fatalf("disable --yes : code %d %s", r.code, r.stderr)
	}
	if c := f.find("DELETE", "/client/v1/antiddos/rules/smtp-outbound"); len(c) != 1 || c[0].Query != "ip=203.0.113.10" {
		t.Errorf("requête : %+v", c)
	}
	// Pas ouvert : 404, code de sortie 4, message et conseil.
	r = run(t, f, "", "smtp", "disable", "203.0.113.11", "--yes")
	if r.code != ExitNotFound || !strings.Contains(r.stderr, "smtp_not_active") || !strings.Contains(r.stderr, "yorkhost smtp status 203.0.113.11") {
		t.Errorf("pas ouvert : code %d %s", r.code, r.stderr)
	}
}

// Chaque code smtp_* de NetOps et du module HostBill a son message français.
func TestSMTPMessagesCoverAllCodes(t *testing.T) {
	codes := []string{"smtp_ip_invalid", "smtp_ip_denied", "smtp_vlan_unmanaged", "smtp_ipv6_unavailable", "smtp_terms_required",
		"smtp_usage_invalid", "smtp_volume_invalid", "smtp_domain_invalid", "smtp_rdns_missing", "smtp_rdns_mismatch",
		"smtp_rdns_generic", "smtp_dnsbl_listed", "smtp_check_unavailable", "smtp_already_active", "smtp_refused_by_noc",
		"smtp_not_active", "smtp_not_eligible", "smtp_too_soon", "smtp_abuse_detected"}
	for _, c := range codes {
		if smtpMessages[c] == "" {
			t.Errorf("message absent pour %s", c)
		}
		if smtpHints[c] == "" {
			t.Errorf("conseil absent pour %s", c)
		}
	}
	// Message anglais remplacé, code et statut conservés (codes de sortie).
	err := translateSMTPError(&api.Error{Status: 400, Code: "smtp_terms_required", Message: "You must accept the mail sending terms"}, "203.0.113.10")
	var ae *api.Error
	if !errors.As(err, &ae) || ae.Code != "smtp_terms_required" || ExitCode(err) != ExitUsage || !strings.HasPrefix(err.Error(), "Vous devez accepter") {
		t.Errorf("traduction : %v", err)
	}
	// Autre code : erreur inchangée.
	other := &api.Error{Status: 403, Code: "missing_scope", RequiredScope: "antiddos:write"}
	if got := translateSMTPError(other, "x"); !errors.Is(got, other) || got.Error() != other.Error() {
		t.Error("erreur hors smtp modifiée")
	}
}
