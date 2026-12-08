package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"motiva-erp/backend/src/features/data/repository"

	"golang.org/x/time/rate"
)

var (
	requestsMutex   sync.Mutex
	requestsClients = map[string]*rate.Limiter{}
)

/**
 * The loan requests of the website are public & each one is saved, so besides the general limit every
 * client only has a few of them, which come back little by little
 */
func LimitLoanRequests(handler http.HandlerFunc) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		ip, err := clientIP(request)

		if err != nil {
			http.Error(response, repository.HttpBadRequest, http.StatusBadRequest)
			return
		}

		requestsMutex.Lock()

		limiter, exists := requestsClients[ip]

		if !exists {
			// the clients that already recovered all of theirs don't have to be remembered
			if len(requestsClients) >= repository.MwMaxClients {
				for key, other := range requestsClients {
					if other.Tokens() >= float64(repository.MwLoanRequestBurst) {
						delete(requestsClients, key)
					}
				}
			}

			limiter = rate.NewLimiter(rate.Every(repository.MwLoanRequestEvery), repository.MwLoanRequestBurst)
			requestsClients[ip] = limiter
		}

		allowed := limiter.Allow()

		requestsMutex.Unlock()

		if !allowed {
			response.Header().Set(repository.HeadRetryAfter, strconv.Itoa(int(repository.MwLoanRequestEvery/time.Second)))
			http.Error(response, repository.HttpTooManyRequest, http.StatusTooManyRequests)
			return
		}

		handler(response, request)
	}
}
