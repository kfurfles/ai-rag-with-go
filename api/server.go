package api

import (
	"context"
	"net/http"

	appConfig "github.com/kfurfles/hfa/api/config"
	"github.com/kfurfles/hfa/config"
	"github.com/kfurfles/hfa/package/log"
)

type Server struct {
	Port   string
	Router *http.ServeMux
	Ctx    *context.Context
	App    *appConfig.AppContext
}

func NewServer() *Server {
	return &Server{
		Port:   config.PORT,
		Router: http.NewServeMux(),
		App:    nil,
	}
}

func (s *Server) Start(ctx context.Context) error {
	s.Ctx = &ctx
	contextApp := appConfig.NewAppContext(ctx)
	s.App = contextApp
	SetupRoutes(s)

	// Log de inicialização
	log.Info("======================================", nil)
	log.Info("  RAG API Server", nil)
	log.Info("======================================", nil)

	log.Info("Starting API server", map[string]interface{}{"port": s.Port})
	if err := http.ListenAndServe(":"+s.Port, s.Router); err != nil {
		log.Error("Server failed: %v", err)
		return err
	}
	return nil
}
