package http

import (
	"log"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"roastcraft-batch-lab-yq/internal/observability"
)

type Middleware struct {
	Logger  *log.Logger
	Metrics *observability.Metrics
	mu      sync.Mutex
	active  int
	limit   int
}

func NewMiddleware(metrics *observability.Metrics) Middleware {
	return Middleware{Logger: log.Default(), Metrics: metrics, limit: 30}
}

func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		start := time.Now()
		m.mu.Lock()
		if m.active >= m.limit {
			m.mu.Unlock()
			http.Error(writer, "请求过多，请稍后重试", http.StatusTooManyRequests)
			return
		}
		m.active++
		m.mu.Unlock()
		defer func() {
			m.mu.Lock()
			m.active--
			m.mu.Unlock()
			if recovered := recover(); recovered != nil {
				if m.Logger != nil {
					m.Logger.Printf("panic: %v\n%s", recovered, debug.Stack())
				}
				http.Error(writer, "服务内部错误", http.StatusInternalServerError)
			}
			if m.Metrics != nil {
				m.Metrics.Request(request.URL.Path, time.Since(start), false)
			}
		}()
		writer.Header().Set("X-Request-ID", time.Now().UTC().Format("20060102150405.000000000"))
		next.ServeHTTP(writer, request)
	})
}
