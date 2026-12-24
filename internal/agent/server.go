package agent

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/risadams/panesthesia/internal/about"
)

// server is what an agent connects to while it is turned on.
type server struct {
	address string
	token   string
	http    *http.Server
	ctx     context.Context // Done once the agent has been stopped.
	stop    context.CancelCauseFunc
}

// serve starts a server for this computer only, on a port that was free and with a new token.
func (s *Service) serve() (*server, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("letting an agent connect: %w", err)
	}
	secret := make([]byte, 32)
	_, _ = rand.Read(secret) // It never fails.
	ctx, stop := context.WithCancelCause(context.Background())
	made := &server{
		address: "http://" + listener.Addr().String() + "/mcp",
		token:   base64.RawURLEncoding.EncodeToString(secret),
		ctx:     ctx, stop: stop,
	}
	tools := s.tools(made)
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return tools }, &mcp.StreamableHTTPOptions{
		// Nothing is kept between requests, so an agent can go on after losing its connection.
		Stateless:           true,
		MaxRequestBodyBytes: 1 << 20,
	})
	made.http = &http.Server{
		Handler:           made.guard(listener.Addr().String(), handler),
		ReadHeaderTimeout: 10 * time.Second,
		ErrorLog:          log.New(io.Discard, "", 0), // It could hold what a request said.
	}
	go func() { _ = made.http.Serve(listener) }()
	return made, nil
}

// guard lets in only a program on this computer that has the token.
//
// A page in a pane, or in any browser here, can send requests to this address as well. It doesn't
// know the token. If it ever did, a browser says where a request comes from, and no agent does.
func (c *server) guard(host string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host { // A site whose name leads here is still another site.
			http.Error(w, "Not here", http.StatusForbidden)
			return
		}
		// Node sends Sec-Fetch-Mode as a browser does, and agents are written in it.
		if r.Header.Values("Origin") != nil || r.Header.Values("Sec-Fetch-Site") != nil {
			http.Error(w, "Not from a browser", http.StatusForbidden)
			return
		}
		token, given := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !given || subtle.ConstantTimeCompare([]byte(token), []byte(c.token)) != 1 {
			http.Error(w, "This needs the token that "+about.Name+" shows", http.StatusUnauthorized)
			return
		}
		if r.URL.Path != "/mcp" {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (c *server) close() {
	c.stop(errStopped)
	_ = c.http.Close()
}
