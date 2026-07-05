package utils

import (
	"net"
	"net/http"
	"strings"
)

// ClientIP retorna o IP do cliente para fins de rate limiting.
// Headers de proxy (X-Forwarded-For, X-Real-IP) só são honrados quando
// trustProxy é true: eles são forjáveis por qualquer cliente, e confiar
// neles sem um proxy reverso na frente permite burlar o limite por IP
// trocando o header a cada requisição.
func ClientIP(r *http.Request, trustProxy bool) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}

	if !trustProxy {
		return host
	}

	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		first := strings.TrimSpace(strings.Split(xff, ",")[0]) // IP original do cliente
		if net.ParseIP(first) != nil {
			return first
		}
	}
	if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
		if net.ParseIP(xrip) != nil {
			return xrip
		}
	}

	return host
}

func OriginalScheme(r *http.Request) string {
	if p := r.Header.Get("X-Forwarded-Proto"); p != "" {
		return p
	}
	if r.TLS != nil {
		return "https"
	}
	return "http"
}

func OriginalHost(r *http.Request) string {
	if h := r.Header.Get("X-Forwarded-Host"); h != "" {
		return h
	}
	return r.Host
}

func OriginalURI(r *http.Request) string {
	// melhor fonte, porque preserva exatamente o que veio de fora
	if u := r.Header.Get("X-Original-URI"); u != "" {
		return u
	}

	path := r.URL.Path
	if prefix := r.Header.Get("X-Forwarded-Prefix"); prefix != "" && !strings.HasPrefix(path, prefix) {
		path = strings.TrimRight(prefix, "/") + path
	}

	if r.URL.RawQuery != "" {
		path += "?" + r.URL.RawQuery
	}
	return path
}

func ExternalURL(r *http.Request) string {
	return OriginalScheme(r) + "://" + OriginalHost(r) + OriginalURI(r)
}
