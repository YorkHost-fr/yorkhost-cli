package cli

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/YorkHost-fr/yorkhost-cli/internal/api"
	"github.com/YorkHost-fr/yorkhost-cli/internal/output"
)

// ------------------------------------------------------------ envoi SMTP direct
//
// Opt-in SMTP : le port 25 sortant est fermé par défaut sur les IP YorkHost
// (587 et 465 restent ouverts). Le client l'ouvre pour une IPv4 d'un VPS ou
// d'un serveur dédié : routes /client/v1/antiddos/rules/smtp-outbound de
// yorkhost-api (scopes antiddos:read / antiddos:write), vérifications chez
// NetOps (reverse DNS, Spamhaus) refaites chaque jour.

const smtpRoute = "/client/v1/antiddos/rules/smtp-outbound"

// smtpTerms : clause mail des CGV, acceptée par --accept-terms.
const smtpTerms = "Je m'engage à n'envoyer que des messages sollicités, à traiter les désinscriptions et les plaintes, " +
	"et j'accepte que l'envoi soit fermé sans préavis en cas de spam ou de listing (clause mail des CGV)."

// smtpMessages : message français de chaque code de refus smtp_* (même liste
// que NetOps et le module HostBill), et de ip_not_owned dans ce contexte.
var smtpMessages = map[string]string{
	"smtp_ip_invalid":        "L'envoi SMTP direct ne s'ouvre que pour une adresse IPv4 de votre VPS ou serveur dédié.",
	"smtp_ip_denied":         "L'envoi SMTP direct n'est pas possible depuis cette adresse (bloc d'adresses exclu de l'envoi de mail).",
	"smtp_vlan_unmanaged":    "L'envoi SMTP direct ne peut pas encore être ouvert en libre-service pour cette adresse.",
	"smtp_ipv6_unavailable":  "L'ouverture du port 25 en IPv6 n'est pas encore disponible en libre-service.",
	"smtp_terms_required":    "Vous devez accepter la clause d'usage de l'envoi de mail.",
	"smtp_usage_invalid":     "Décrivez l'usage prévu (10 à 500 caractères).",
	"smtp_volume_invalid":    "Indiquez un volume journalier entre 1 et 1 000 000 messages.",
	"smtp_domain_invalid":    "Domaine d'envoi invalide : indiquez un nom de domaine, par exemple « exemple.fr ».",
	"smtp_rdns_missing":      "Aucun reverse DNS n'est configuré pour cette adresse.",
	"smtp_rdns_mismatch":     "Le reverse DNS de cette adresse ne résout pas vers elle.",
	"smtp_rdns_generic":      "Le reverse DNS de cette adresse est un nom générique.",
	"smtp_dnsbl_listed":      "Cette adresse est listée par Spamhaus.",
	"smtp_check_unavailable": "La vérification est momentanément indisponible ; le port 25 reste fermé.",
	"smtp_already_active":    "Le port 25 sortant est déjà ouvert sur cette adresse.",
	"smtp_refused_by_noc":    "Le port 25 a été fermé par notre équipe pour cette adresse.",
	"smtp_not_active":        "Le port 25 sortant n'est pas ouvert sur cette adresse.",
	"smtp_not_eligible":      "L'envoi SMTP direct est réservé aux comptes avec au moins une facture payée ou plus de 30 jours d'ancienneté, et sans facture impayée en retard.",
	"smtp_too_soon":          "Vérification trop rapprochée : patientez quelques instants avant de réessayer.",
	"smtp_abuse_detected":    "Un envoi massif a été détecté depuis cette adresse : le port 25 a été refermé.",
	"ip_not_owned":           "Cette adresse n'est pas celle d'un VPS ou d'un serveur dédié de votre compte (ou elle est hors de la restriction de la clé API).",
}

// smtpHints : conseil d'action par code (%s = IP).
var smtpHints = map[string]string{
	"smtp_ip_invalid":        "IP de vos services : yorkhost antiddos rules list",
	"smtp_ip_denied":         "utilisez un relais SMTP authentifié (ports 587 ou 465 : Gmail, Microsoft 365, Brevo…)",
	"smtp_vlan_unmanaged":    "contactez le support : yorkhost ticket create",
	"smtp_ipv6_unavailable":  "utilisez une IPv4, ou contactez le support : yorkhost ticket create",
	"smtp_terms_required":    "relancez avec --accept-terms après avoir lu la clause (yorkhost smtp enable --help)",
	"smtp_usage_invalid":     "corrigez --usage (10 à 500 caractères)",
	"smtp_volume_invalid":    "corrigez --daily-volume (1 à 1 000 000)",
	"smtp_domain_invalid":    "corrigez --domain (ex. exemple.fr)",
	"smtp_rdns_missing":      "configurez un reverse DNS vers le nom de votre serveur mail : yorkhost api -X PUT /rdns/%s -F hostname=mail.exemple.fr",
	"smtp_rdns_mismatch":     "créez l'enregistrement A du nom choisi vers %s, puis réessayez",
	"smtp_rdns_generic":      "configurez un reverse DNS à votre nom : yorkhost api -X PUT /rdns/%s -F hostname=mail.exemple.fr",
	"smtp_dnsbl_listed":      "corrigez la cause, demandez le retrait sur https://check.spamhaus.org, puis réessayez",
	"smtp_check_unavailable": "réessayez plus tard",
	"smtp_already_active":    "état : yorkhost smtp status %s",
	"smtp_refused_by_noc":    "contactez le support pour le rouvrir : yorkhost ticket create",
	"smtp_not_active":        "état : yorkhost smtp status %s",
	"smtp_not_eligible":      "réglez les factures en retard (yorkhost invoice list) ou contactez le support",
	"smtp_too_soon":          "réessayez dans un instant",
	"smtp_abuse_detected":    "contactez le support : yorkhost ticket create",
	"ip_not_owned":           "IP éligibles (VPS ou serveur dédié) : yorkhost antiddos rules list",
}

// smtpStatusLabels : statut d'un opt-in en clair.
var smtpStatusLabels = map[string]string{
	"active":   "ouvert",
	"disabled": "fermé (par vous)",
	"revoked":  "fermé automatiquement",
	"refused":  "fermé par notre équipe",
}

var smtpDNSBLLabels = map[string]string{
	"clean":          "non listée",
	"listed":         "listée",
	"not_configured": "vérification non configurée",
	"error":          "vérification impossible",
}

// smtpError : refus de l'API en français. Le message du serveur est gardé
// quand il est déjà en français (il est alors plus précis : nom du reverse
// DNS, listes Spamhaus, motif d'inéligibilité) ; sinon celui de la table.
type smtpError struct {
	cause     *api.Error
	msg, hint string
}

func (e *smtpError) Error() string {
	s := fmt.Sprintf("%s (HTTP %d, %s)", e.msg, e.cause.Status, e.cause.Code)
	if e.hint != "" {
		s += "\n  → " + e.hint
	}
	return s
}

func (e *smtpError) Unwrap() error { return e.cause }

func translateSMTPError(err error, ip string) error {
	var ae *api.Error
	if !errors.As(err, &ae) {
		return err
	}
	fr, ok := smtpMessages[ae.Code]
	if !ok {
		return err
	}
	msg := fr
	if m := strings.TrimSpace(ae.Message); m != "" && !isASCII(m) {
		msg = m
	}
	hint := smtpHints[ae.Code]
	if strings.Contains(hint, "%s") {
		hint = fmt.Sprintf(hint, ip)
	}
	if ae.Code == "smtp_too_soon" && ae.RetryAfter > 0 {
		hint = fmt.Sprintf("réessayez dans %s", ae.RetryAfter)
	}
	return &smtpError{cause: ae, msg: msg, hint: hint}
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func smtpIPArg(args []string) (string, error) {
	ip := strings.TrimSpace(args[0])
	if ip == "" {
		return "", usageErr(errors.New("adresse IP requise"))
	}
	return ip, nil
}

func newSMTPCmd(a *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "smtp",
		Short: "Envoi SMTP direct : ouvrir ou fermer le port 25 sortant d'une IP",
		Long: `Le port 25 sortant est fermé par défaut sur les IP YorkHost pour protéger leur
réputation. Les ports 587 et 465 (soumission authentifiée vers un relais : Gmail,
Microsoft 365, Brevo, votre hébergeur mail) restent ouverts.

Si vous exploitez vous-même un serveur mail sur une IPv4 de votre VPS ou serveur dédié,
vous pouvez y ouvrir le port 25. Conditions : compte avec au moins une facture payée ou
plus de 30 jours d'ancienneté, sans facture impayée en retard ; reverse DNS configuré,
à votre nom, qui résout vers l'adresse ; adresse non listée par Spamhaus. Ces
vérifications sont refaites chaque jour : en cas d'échec, le port 25 est refermé
automatiquement et le motif apparaît dans « yorkhost smtp status ».

Permissions de la clé API : antiddos:read (état), antiddos:write (ouvrir, fermer).`,
	}

	// --- status -------------------------------------------------------------
	status := &cobra.Command{
		Use:     "status <ip>",
		Aliases: []string{"get"},
		Short:   "État du port 25 sortant d'une IP et éligibilité du compte",
		Example: `  yorkhost smtp status 203.0.113.10
  yorkhost smtp status 203.0.113.10 -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ip, err := smtpIPArg(args)
			if err != nil {
				return err
			}
			var m map[string]any
			if err := a.Client().Get(ctx(cmd), smtpRoute, url.Values{"ip": {ip}}, &m); err != nil {
				return translateSMTPError(err, ip)
			}
			optin, _ := m["optin"].(map[string]any)
			elig, _ := m["eligibility"].(map[string]any)
			obj := map[string]any{"ip": m["ip"], "state": smtpState(optin), "eligible": smtpEligible(elig)}
			for k, v := range optin {
				obj["optin_"+k] = v
			}
			if err := a.Printer.Object(m, obj, []output.Field{
				{Header: "IP", Path: "ip"},
				{Header: "Port 25 sortant", Path: "state"},
				{Header: "Reverse DNS", Path: "optin_rdns"},
				{Header: "Spamhaus", Path: "optin_dnsbl", Format: func(v any) string {
					if l, ok := smtpDNSBLLabels[output.Text(v)]; ok {
						return l
					}
					return output.Text(v)
				}},
				{Header: "Domaine d'envoi", Path: "optin_sending_domain"},
				{Header: "Volume journalier", Path: "optin_daily_volume"},
				{Header: "Usage", Path: "optin_usage", Wide: true},
				{Header: "Dernière vérification", Path: "optin_checked_at", Format: output.Date},
				{Header: "Fermé le", Path: "optin_closed_at", Format: output.Date},
				{Header: "Motif", Value: func(r map[string]any) any { return smtpClosedReason(r) }},
				{Header: "Compte éligible", Path: "eligible"},
				{Header: "Mis à jour", Path: "optin_updated_at", Format: output.Date, Wide: true},
			}); err != nil || a.Printer.Machine() {
				return err
			}
			if m["dnsbl_configured"] == false {
				a.Printer.Warn("La vérification Spamhaus n'est pas encore active côté YorkHost : seul le reverse DNS est vérifié.")
			}
			st := str(optin, "status")
			switch {
			case st == "active":
				a.Printer.Info("Fermer : yorkhost smtp disable %s", ip)
			case st == "refused":
				a.Printer.Info("Réouverture par le support seulement : yorkhost ticket create")
			case elig != nil && elig["eligible"] == false:
				if r := str(elig, "reason"); r != "" {
					a.Printer.Info("%s", r)
				}
			default:
				a.Printer.Info("Ouvrir : yorkhost smtp enable %s --usage \"…\" --daily-volume 200 --domain exemple.fr --accept-terms", ip)
			}
			return nil
		},
	}

	// --- enable -------------------------------------------------------------
	var (
		usage, domain string
		volume        int
		acceptTerms   bool
	)
	enable := &cobra.Command{
		Use:   "enable <ip>",
		Short: "Ouvrir le port 25 sortant d'une IP (après vérification)",
		Long: `Ouvre le port 25 sortant d'une IPv4 de votre VPS ou serveur dédié pour le serveur mail
que vous y exploitez. YorkHost vérifie d'abord le compte, puis l'adresse (reverse DNS
configuré, à votre nom et qui résout vers l'adresse ; pas de listing Spamhaus).
L'ouverture est effective sous quelques minutes ; les vérifications sont refaites chaque jour.

--accept-terms vaut acceptation de la clause mail des CGV :
  « ` + smtpTerms + ` »
Sans --accept-terms, la clause est affichée et acceptée interactivement.`,
		Example: `  yorkhost smtp enable 203.0.113.10 --usage "Postfix pour les mails transactionnels de mon site" \
    --daily-volume 200 --domain exemple.fr --accept-terms`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ip, err := smtpIPArg(args)
			if err != nil {
				return err
			}
			var missing []string
			if strings.TrimSpace(usage) == "" {
				missing = append(missing, "--usage")
			}
			if !cmd.Flags().Changed("daily-volume") {
				missing = append(missing, "--daily-volume")
			}
			if strings.TrimSpace(domain) == "" {
				missing = append(missing, "--domain")
			}
			if len(missing) > 0 {
				return usageErr(fmt.Errorf("%s requis (voir yorkhost smtp enable --help)", strings.Join(missing, ", ")))
			}
			if volume < 1 {
				return usageErr(errors.New(smtpMessages["smtp_volume_invalid"]))
			}
			if !acceptTerms {
				// La clause n'est jamais acceptée implicitement (--yes ne suffit pas).
				if !a.Prompt.Interactive {
					return usageErr(errors.New("--accept-terms requis : " + smtpMessages["smtp_terms_required"] + "\n  « " + smtpTerms + " »"))
				}
				a.Printer.Info("Clause mail des CGV :\n  « %s »", smtpTerms)
				if err := a.Prompt.Confirm(fmt.Sprintf("Acceptez-vous cette clause et demandez-vous l'ouverture du port 25 sortant de %s ? Vous êtes responsable des messages envoyés depuis cette adresse.", ip), false); err != nil {
					return err
				}
			}
			req := map[string]any{
				"ip":             ip,
				"usage":          strings.TrimSpace(usage),
				"daily_volume":   volume,
				"sending_domain": strings.TrimSpace(domain),
				"accept_terms":   true,
			}
			a.Printer.Info("Vérification de %s (reverse DNS, Spamhaus)…", ip)
			var res map[string]any
			if _, err := a.Client().Post(ctx(cmd), smtpRoute, req, &res); err != nil {
				return translateSMTPError(err, ip)
			}
			if a.Printer.Machine() {
				return a.Printer.Raw(res)
			}
			optin, _ := res["optin"].(map[string]any)
			a.Printer.Success("Adresse %s vérifiée (reverse DNS %s) : le port 25 sortant sera ouvert sous quelques minutes. Suivi : yorkhost smtp status %s",
				ip, output.Text(optin["rdns"]), ip)
			return nil
		},
	}
	ef := enable.Flags()
	ef.StringVar(&usage, "usage", "", "usage prévu, 10 à 500 caractères (ex. \"Postfix pour les mails de mon site\")")
	ef.IntVar(&volume, "daily-volume", 0, "volume journalier estimé (messages, 1 à 1 000 000)")
	ef.StringVar(&domain, "domain", "", "domaine d'envoi (ex. exemple.fr)")
	ef.BoolVar(&acceptTerms, "accept-terms", false, "j'accepte la clause mail des CGV (voir l'aide)")

	// --- disable ------------------------------------------------------------
	disable := &cobra.Command{
		Use:   "disable <ip>",
		Short: "Refermer le port 25 sortant d'une IP",
		Example: `  yorkhost smtp disable 203.0.113.10
  yorkhost smtp disable 203.0.113.10 --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ip, err := smtpIPArg(args)
			if err != nil {
				return err
			}
			if err := a.Prompt.Confirm(fmt.Sprintf("Fermer le port 25 sortant de %s ? Les mails envoyés directement depuis cette adresse ne partiront plus (587 et 465 restent ouverts).", ip), a.Yes); err != nil {
				return err
			}
			var res map[string]any
			if err := a.Client().Delete(ctx(cmd), smtpRoute, url.Values{"ip": {ip}}, &res); err != nil {
				return translateSMTPError(err, ip)
			}
			if a.Printer.Machine() {
				return a.Printer.Raw(res)
			}
			a.Printer.Success("Port 25 sortant de %s refermé : effectif sous quelques minutes.", ip)
			return nil
		},
	}

	cmd.AddCommand(status, enable, disable)
	return cmd
}

// smtpState : état lisible d'un opt-in (nil : jamais demandé).
func smtpState(o map[string]any) string {
	if o == nil {
		return "fermé (par défaut)"
	}
	st := str(o, "status")
	if st == "active" && len(strs(o["applied_on"])) == 0 {
		return "ouverture en cours"
	}
	if l, ok := smtpStatusLabels[st]; ok {
		if o["forced"] == true {
			l += " (par notre équipe)"
		}
		return l
	}
	return st
}

// smtpEligible : éligibilité lisible (nil : illisible pour le moment).
func smtpEligible(e map[string]any) string {
	switch {
	case e == nil:
		return "inconnu pour le moment"
	case e["eligible"] == true:
		return "oui"
	}
	return "non"
}

// smtpClosedReason : motif de fermeture d'un opt-in (champs optin_*).
func smtpClosedReason(r map[string]any) any {
	code := str(r, "optin_closed_code")
	reason := str(r, "optin_closed_reason")
	if fr, ok := smtpMessages[code]; ok && (reason == "" || isASCII(reason)) {
		reason = fr
	}
	if reason == "" {
		return nil
	}
	return reason
}
