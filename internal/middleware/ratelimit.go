package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"rate-limiter/internal/ratelimiter"
)

// RateLimitMiddleware representa o middleware de rate limiting
type RateLimitMiddleware struct {
	rateLimiter *ratelimiter.RateLimiter
}

// ErrorResponse representa a resposta de erro quando o limite é excedido
type ErrorResponse struct {
	Message string `json:"message"`
	Error   string `json:"error"`
}

// NewRateLimitMiddleware cria uma nova instância do middleware
func NewRateLimitMiddleware(rateLimiter *ratelimiter.RateLimiter) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		rateLimiter: rateLimiter,
	}
}

// Handler é o middleware HTTP que aplica rate limiting
func (m *RateLimitMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Obtém o IP do cliente
		clientIP := m.getClientIP(r)

		// Verifica se há token de API
		apiKey := r.Header.Get("API_KEY")

		var result *ratelimiter.Result
		var err error

		// Se há token, verifica rate limit por token (prioridade)
		if apiKey != "" {
			result, err = m.rateLimiter.CheckToken(ctx, apiKey)
		} else {
			// Caso contrário, verifica por IP
			result, err = m.rateLimiter.CheckIP(ctx, clientIP)
		}

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Define headers de rate limiting
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(result.ResetTime.Unix(), 10))

		// Se não permitido, retorna 429
		if !result.Allowed {
			w.Header().Set("Retry-After", strconv.Itoa(int(result.RetryAfter.Seconds())))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)

			errorResp := ErrorResponse{
				Message: "you have reached the maximum number of requests or actions allowed within a certain time frame",
				Error:   "rate_limit_exceeded",
			}

			json.NewEncoder(w).Encode(errorResp)
			return
		}

		// Continua para o próximo handler
		next.ServeHTTP(w, r)
	})
}

// getClientIP obtém o IP do cliente considerando proxies e load balancers
func (m *RateLimitMiddleware) getClientIP(r *http.Request) string {
	// Verifica headers de proxy em ordem de prioridade
	headers := []string{
		"X-Forwarded-For",
		"X-Real-IP",
		"X-Client-IP",
		"CF-Connecting-IP", // Cloudflare
	}

	for _, header := range headers {
		if ip := r.Header.Get(header); ip != "" {
			// X-Forwarded-For pode conter múltiplos IPs separados por vírgula
			// O primeiro é o IP original do cliente
			if header == "X-Forwarded-For" {
				if firstIP := getFirstIP(ip); firstIP != "" {
					return firstIP
				}
			} else {
				return ip
			}
		}
	}

	// Fallback para RemoteAddr
	return r.RemoteAddr
}

// getFirstIP extrai o primeiro IP de uma string com múltiplos IPs
func getFirstIP(ips string) string {
	for i, char := range ips {
		if char == ',' || char == ' ' {
			return ips[:i]
		}
	}
	return ips
}

// RateLimitInfo retorna informações sobre o rate limit para debugging
type RateLimitInfo struct {
	ClientIP  string `json:"client_ip"`
	APIKey    string `json:"api_key,omitempty"`
	Remaining int    `json:"remaining"`
	ResetTime int64  `json:"reset_time"`
}

// InfoHandler retorna informações sobre o status atual do rate limit
func (m *RateLimitMiddleware) InfoHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := context.Background()
		clientIP := m.getClientIP(r)
		apiKey := r.Header.Get("API_KEY")

		var result *ratelimiter.Result
		var err error

		if apiKey != "" {
			result, err = m.rateLimiter.CheckToken(ctx, apiKey)
		} else {
			result, err = m.rateLimiter.CheckIP(ctx, clientIP)
		}

		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		info := RateLimitInfo{
			ClientIP:  clientIP,
			APIKey:    apiKey,
			Remaining: result.Remaining,
			ResetTime: result.ResetTime.Unix(),
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(info)
	}
}
