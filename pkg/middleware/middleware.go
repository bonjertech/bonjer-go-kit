package middleware

import (
	"sync"
	"time"

	"github.com/bonjertech/bonjer-go-kit/pkg/options"
	"golang.org/x/time/rate"
)

type Middleware struct {
	Options  options.Options
	visitors map[string]*rate.Limiter
	mu       sync.Mutex
}

func NewMiddleware(opt options.Options) *Middleware {
	return &Middleware{
		Options:  opt,
		visitors: make(map[string]*rate.Limiter),
	}
}

func (m *Middleware) GetLimiter(ip string, allowPerSecond int, allowBurst int, cleanUp time.Duration) *rate.Limiter {
	m.mu.Lock()
	defer m.mu.Unlock()

	limiter, exists := m.visitors[ip]
	if !exists {
		limiter = rate.NewLimiter(rate.Limit(allowPerSecond), allowBurst)
		m.visitors[ip] = limiter

		go func() {
			time.Sleep(cleanUp)
			m.mu.Lock()
			delete(m.visitors, ip)
			m.mu.Unlock()
		}()
	}

	return limiter
}
