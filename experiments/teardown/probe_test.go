package teardownexp

import (
	"io"
	"net"
	"sync"
	"time"
)

// Socket buffer sizes, kept small so that a phone that stops reading blocks
// the gateway's writes within milliseconds instead of after megabytes.
const (
	phoneRcvBuf   = 4096
	gatewaySndBuf = 4096
)

type stamp struct {
	t time.Time
	n int
}

// connLog records what the gateway did on one socket.
type connLog struct {
	mu       sync.Mutex
	writes   []stamp // writes by the gateway that succeeded
	closedAt time.Time
}

func (l *connLog) wrote(n int) {
	l.mu.Lock()
	l.writes = append(l.writes, stamp{time.Now(), n})
	l.mu.Unlock()
}

func (l *connLog) closed() {
	l.mu.Lock()
	if l.closedAt.IsZero() {
		l.closedAt = time.Now()
	}
	l.mu.Unlock()
}

func (l *connLog) snapshot() ([]stamp, time.Time) {
	if l == nil {
		return nil, time.Time{}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]stamp(nil), l.writes...), l.closedAt
}

// countConn wraps a TCP socket on the gateway side. It keeps the methods the
// proxy and the gateway rely on, including CloseWrite for half-closes.
type countConn struct {
	*net.TCPConn
	log *connLog
}

func (c *countConn) Write(p []byte) (int, error) {
	n, err := c.TCPConn.Write(p)
	if n > 0 {
		c.log.wrote(n)
	}
	return n, err
}

func (c *countConn) Close() error {
	c.log.closed()
	return c.TCPConn.Close()
}

// ReadFrom and WriteTo send copies through Write, so that io.Copy cannot
// bypass the log through the TCP socket's own fast paths.
func (c *countConn) ReadFrom(r io.Reader) (int64, error) {
	return io.Copy(struct{ io.Writer }{c}, r)
}

func (c *countConn) WriteTo(w io.Writer) (int64, error) {
	return io.Copy(w, struct{ io.Reader }{c.TCPConn})
}

// smallBufListener gives every accepted socket a small send buffer and a log.
type smallBufListener struct{ net.Listener }

func (l smallBufListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	tc := c.(*net.TCPConn)
	_ = tc.SetWriteBuffer(gatewaySndBuf)
	return &countConn{TCPConn: tc, log: &connLog{}}, nil
}

// probe gathers what happened to one request in one scenario run.
type probe struct {
	phone   *connLog // gateway to phone
	backend *connLog // gateway to backend
	doneAt  time.Time

	sawEndAt        time.Time // when the phone first saw the connection end
	readAfterResume int64
	stalled         bool
	newSessionBytes int64
	judged          bool
}

type recorder struct {
	mu     sync.Mutex
	probes map[string]*probe
}

func newRecorder() *recorder { return &recorder{probes: map[string]*probe{}} }

func (r *recorder) get(id string) *probe {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.probes[id]
	if p == nil {
		p = &probe{}
		r.probes[id] = p
	}
	return p
}

func (r *recorder) update(id string, f func(*probe)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.probes[id]
	if p == nil {
		p = &probe{}
		r.probes[id] = p
	}
	f(p)
}

func (r *recorder) view(id string) probe {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p := r.probes[id]; p != nil {
		return *p
	}
	return probe{}
}
