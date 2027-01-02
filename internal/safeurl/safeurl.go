// Package safeurl : règle unique pour les adresses contactées ou ouvertes par
// le CLI : https://, ou http:// vers la machine locale (développement).
package safeurl

import (
	"errors"
	"net"
	"net/http"
	"net/url"
)

// ErrUnsafe : adresse refusée.
var ErrUnsafe = errors.New("seules les adresses https:// sont acceptées (http:// : machine locale uniquement)")

// Check refuse http:// vers une autre machine, file:, smb:, les schémas
// d'application, les chemins et les options de ligne de commande.
func Check(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return ErrUnsafe
	}
	return check(u)
}

func check(u *url.URL) error {
	host := u.Hostname()
	if host != "" && (u.Scheme == "https" || u.Scheme == "http" && isLoopback(host)) {
		return nil
	}
	return ErrUnsafe
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}

// Transport applique la règle à chaque requête, redirections comprises, avant
// tout envoi : ni jeton ni donnée ne part en clair.
type Transport struct{}

// RoundTrip : voir http.RoundTripper.
func (Transport) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := check(r.URL); err != nil {
		if r.Body != nil {
			_ = r.Body.Close()
		}
		return nil, err
	}
	return http.DefaultTransport.RoundTrip(r)
}
