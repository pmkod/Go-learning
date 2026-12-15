package classifier

import "strings"

// HTTPCategory classe un code de statut HTTP à l'aide d'un switch sans expression.
func HTTPCategory(code int) string {
	switch {
	case code >= 100 && code <= 199:
		return "1xx Informational"
	case code >= 200 && code <= 299:
		return "2xx Success"
	case code >= 300 && code <= 399:
		return "3xx Redirection"
	case code >= 400 && code <= 499:
		return "4xx Client Error"
	case code >= 500 && code <= 599:
		return "5xx Server Error"
	default:
		return "Unknown"
	}
}

// IsIdempotentMethod indique si une méthode HTTP est idempotente selon la RFC 9110.
func IsIdempotentMethod(method string) bool {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case "GET", "HEAD", "PUT", "DELETE", "OPTIONS":
		return true
	default:
		return false
	}
}

// RetryDelaySeconds retourne le délai de réessai en secondes selon le code HTTP,
// en illustrant l'évaluation ordonnée de haut en bas d'un switch.
func RetryDelaySeconds(code int) int {
	switch code {
	case 429:
		return 60
	case 502, 503, 504:
		return 5
	default:
		return 0
	}
}
