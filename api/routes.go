package api

import (
	"net/http"

	"github.com/kfurfles/hfa/api/handles/direct"
	"github.com/kfurfles/hfa/api/rag"
	"github.com/kfurfles/hfa/package/log"
)

func SetupRoutes(s *Server) {
	// Middleware para logging e CORS
	loggingMux := http.NewServeMux()

	mux := s.Router
	ragService := rag.NewRagService(s.App)
	direct := direct.NewDirectHandler(ragService)

	router := Controller(loggingMux)

	// Direct API
	router.Post("/direct/json", direct.HandleJson)
	router.Post("/direct/html", direct.HandleHTML)
	router.Post("/direct/text", direct.HandleText)

	mux.Handle("/", corsMiddleware(loggingMiddleware(loggingMux)))

	log.Info("Routes configured successfully", nil)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Permitir requisições de qualquer origem (desenvolvimento)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Tratar preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Info("Request", map[string]interface{}{
			"method": r.Method,
			"path":   r.URL.Path,
			"remote": r.RemoteAddr,
		})
		next.ServeHTTP(w, r)
	})
}
