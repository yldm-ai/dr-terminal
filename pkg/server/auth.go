package server

import (
	"crypto/subtle"
	"net"
	"strings"
)

// validateAuthToken reports whether tok matches the server's configured
// static bearer token (Options.Token).
func (s *Server) validateAuthToken(tok string) bool {
	tok = strings.TrimSpace(tok)
	if tok == "" || s.opts.Token == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(tok), []byte(s.opts.Token)) == 1
}

func isLoopbackRemoteAddr(remoteAddr string) bool {
	remoteAddr = strings.TrimSpace(remoteAddr)
	if remoteAddr == "" || remoteAddr == "stdio" {
		return true
	}
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	if idx := strings.IndexByte(host, '%'); idx >= 0 {
		host = host[:idx]
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
