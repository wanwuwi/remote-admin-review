// Package teardownexp is a throwaway experiment, not the gateway. It compares
// two ways for a Go reverse proxy to end a sign-in session's traffic:
//
//   - CancelOnly, the control: each forwarded request's context is derived
//     from the session, and ending the session cancels it. Nothing else.
//   - Corrected: as CancelOnly, and the gateway also holds each phone-side
//     socket that the proxy takes over, closes it itself when the session
//     ends, and gives ordinary responses a write deadline.
//
// Sign-in, TOTP, routes and header checks are out of scope. See README.md.
package teardownexp

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"time"
)

// Mode selects how a session's traffic is ended.
type Mode string

const (
	CancelOnly Mode = "cancel-only"
	Corrected  Mode = "corrected"
)

var errSessionEnded = errors.New("session ended")

// Session is one sign-in with one fixed deadline.
type Session struct {
	ID       string
	User     string
	Deadline time.Time

	mode   Mode
	ctx    context.Context
	cancel context.CancelFunc
	timer  *time.Timer

	mu     sync.Mutex
	ended  bool
	conns  map[net.Conn]struct{}
	aborts map[int]func()
	next   int
}

// Ended reports whether the session has ended.
func (s *Session) Ended() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ended
}

// register records a phone-side socket the proxy has taken over. It reports
// false if the session has already ended, so the caller must close it.
func (s *Session) register(c net.Conn) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ended {
		return false
	}
	s.conns[c] = struct{}{}
	return true
}

func (s *Session) unregister(c net.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.conns, c)
}

// addAbort records a function that interrupts one ordinary response.
func (s *Session) addAbort(f func()) (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ended {
		return 0, false
	}
	s.next++
	s.aborts[s.next] = f
	return s.next, true
}

func (s *Session) removeAbort(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.aborts, id)
}

// End stops all of the session's traffic. It is safe to call more than once.
func (s *Session) End() {
	s.mu.Lock()
	if s.ended {
		s.mu.Unlock()
		return
	}
	s.ended = true
	conns, aborts := s.conns, s.aborts
	s.conns, s.aborts = nil, nil
	s.mu.Unlock()

	s.timer.Stop()
	s.cancel() // Ends every request context derived from the session.
	if s.mode != Corrected {
		return
	}
	for c := range conns {
		abortClose(c)
	}
	for _, f := range aborts {
		f()
	}
}

// abortClose closes a socket with an immediate reset, so that nothing still
// queued in the gateway's send buffer reaches the phone afterwards. Closing a
// socket also wakes any read or write blocked on it.
func abortClose(c net.Conn) {
	if l, ok := c.(interface{ SetLinger(int) error }); ok {
		_ = l.SetLinger(0)
	}
	_ = c.Close()
}

// Gateway forwards authenticated requests to one backend.
type Gateway struct {
	mode  Mode
	proxy *httputil.ReverseProxy

	mu       sync.Mutex
	sessions map[string]*Session

	// beforeHijack, if set, runs just before the proxy takes over a
	// connection. The experiment uses it to widen the interval between
	// admitting a request and its upgrade.
	beforeHijack atomic.Pointer[func(*Session)]
}

// NewGateway returns a gateway in the given mode.
func NewGateway(mode Mode, backend *url.URL, transport http.RoundTripper) *Gateway {
	g := &Gateway{mode: mode, sessions: map[string]*Session{}}
	g.proxy = &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(backend)
			pr.Out.Host = backend.Host
		},
		Transport: transport,
		ErrorLog:  log.New(io.Discard, "", 0),
	}
	return g
}

// SignIn starts a session. A new sign-in ends the user's earlier sessions
// and their connections; it never extends them.
func (g *Gateway) SignIn(user string, lifetime time.Duration) *Session {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Session{
		ID:       newID(),
		User:     user,
		Deadline: time.Now().Add(lifetime),
		mode:     g.mode,
		ctx:      ctx,
		cancel:   cancel,
		conns:    map[net.Conn]struct{}{},
		aborts:   map[int]func(){},
	}
	s.timer = time.AfterFunc(lifetime, s.End)

	g.mu.Lock()
	var earlier []*Session
	for id, o := range g.sessions {
		if o.User == user {
			earlier = append(earlier, o)
			delete(g.sessions, id)
		}
	}
	g.sessions[s.ID] = s
	g.mu.Unlock()

	for _, o := range earlier {
		o.End()
	}
	return s
}

// SignOut ends one session.
func (g *Gateway) SignOut(id string) {
	g.mu.Lock()
	s := g.sessions[id]
	delete(g.sessions, id)
	g.mu.Unlock()
	if s != nil {
		s.End()
	}
}

// EndAll ends every session, as the gateway does before shutting down.
func (g *Gateway) EndAll() {
	g.mu.Lock()
	all := g.sessions
	g.sessions = map[string]*Session{}
	g.mu.Unlock()
	for _, s := range all {
		s.End()
	}
}

func (g *Gateway) lookup(r *http.Request) *Session {
	c, err := r.Cookie("gw")
	if err != nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.sessions[c.Value]
}

// ServeHTTP checks the session before anything is forwarded, then forwards
// the request with a context that ends with the session.
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s := g.lookup(r)
	if s == nil || s.Ended() || !time.Now().Before(s.Deadline) {
		http.Error(w, "sign in again", http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	stop := context.AfterFunc(s.ctx, cancel)
	defer stop()

	hw := &hijackWriter{ResponseWriter: w, g: g, s: s}
	defer hw.release()

	if g.mode == Corrected {
		rc := http.NewResponseController(w)
		_ = rc.SetWriteDeadline(s.Deadline)
		id, ok := s.addAbort(func() { _ = rc.SetWriteDeadline(time.Now()) })
		if !ok {
			http.Error(w, "sign in again", http.StatusUnauthorized)
			return
		}
		defer s.removeAbort(id)
		// A keep-alive connection must not carry this deadline into the
		// next request.
		defer func() { _ = rc.SetWriteDeadline(time.Time{}) }()
	}

	out := r.WithContext(ctx)
	out.Header.Del("Cookie") // The gateway's own cookie never reaches the backend.
	g.proxy.ServeHTTP(hw, out)
}

// hijackWriter sees every connection the proxy takes over. In both modes it
// runs the experiment's hook; in Corrected mode it also registers the socket
// with the session, or closes it at once if the session has already ended.
type hijackWriter struct {
	http.ResponseWriter
	g    *Gateway
	s    *Session
	conn net.Conn
}

func (h *hijackWriter) Unwrap() http.ResponseWriter { return h.ResponseWriter }

func (h *hijackWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if f := h.g.beforeHijack.Load(); f != nil {
		(*f)(h.s)
	}
	conn, brw, err := http.NewResponseController(h.ResponseWriter).Hijack()
	if err != nil {
		return nil, nil, err
	}
	if h.g.mode == Corrected {
		if !h.s.register(conn) {
			abortClose(conn)
			return nil, nil, errSessionEnded
		}
		h.conn = conn
	}
	return conn, brw, nil
}

// release forgets a taken-over socket once its handler has returned.
func (h *hijackWriter) release() {
	if h.conn != nil {
		h.s.unregister(h.conn)
	}
}

func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
