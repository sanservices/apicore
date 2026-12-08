// Package reqctx holds the request-context enrichment shared by the Echo
// middleware and the gRPC interceptors.
package reqctx

import (
	"context"
	"net"
	"strings"
	"time"

	"github.com/dchest/uniuri"
	logger "github.com/sanservices/apilogger/v2"
)

// RealIPHeader is the header/metadata key holding the client IP set by a proxy.
const RealIPHeader = "x-real-ip"

// MaxRequestIDLength is the longest client-supplied request id that is accepted.
const MaxRequestIDLength = 128

// validRequestID reports whether a client-supplied request id is safe to adopt: non-empty, at most
// MaxRequestIDLength bytes, and made only of letters, digits and . _ : - (no whitespace, quotes
// or control characters that could forge or break log lines).
func validRequestID(id string) bool {
	if id == "" || len(id) > MaxRequestIDLength {
		return false
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '.', r == '_', r == ':', r == '-':
		default:
			return false
		}
	}
	return true
}

// clientIP returns the trimmed x-real-ip value when it is a literal IP address, else "".
func clientIP(v string) string {
	v = strings.TrimSpace(v)
	if net.ParseIP(v) == nil {
		return ""
	}
	return v
}

// Enrich stores the apilogger request values in ctx and returns the new context
// together with the request id. get looks up a header/metadata key, returning ""
// if absent; peerAddr is the transport's remote address, used when RealIPHeader
// is absent or is not a valid IP.
//
// The request id is adopted from the client only when it passes validRequestID; otherwise a new
// one is generated. Note x-real-ip is still client-controlled unless a trusted proxy sets it.
func Enrich(ctx context.Context, get func(key string) string, peerAddr string) (context.Context, string) {
	id := get(logger.RequestIDKey)
	if !validRequestID(id) {
		id = uniuri.New()
	}

	addr := clientIP(get(RealIPHeader))
	if addr == "" {
		addr = peerAddr
	}

	ctx = context.WithValue(ctx, logger.APIKEY, get(logger.APIKEY))
	ctx = context.WithValue(ctx, logger.RequestIDKey, id)
	ctx = context.WithValue(ctx, logger.RemoteAddrKey, addr)
	ctx = context.WithValue(ctx, logger.SessionIDKey, get(logger.SessionIDKey))
	ctx = context.WithValue(ctx, logger.StartTime, time.Now())

	return ctx, id
}
