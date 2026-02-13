package server

import (
	"log"
	"net/http"

	"github.com/ratufatma/axis/internal/context"
)

type HandlerFunc func(*context.Context)
type Middleware func(HandlerFunc) HandlerFunc

type Server struct {
	addr        string
	mux         *http.ServeMux
	middlewares []Middleware
}

func New(addr string) *Server {
	return &Server{
		addr: addr,
		mux:  http.NewServeMux(),
	}
}

func (s *Server) Use(mw Middleware) {
	s.middlewares = append(s.middlewares, mw)
}

func (s *Server) Handle(pattern string, handler HandlerFunc) {
	finalHandler := handler

	// Apply middleware in reverse order
	for i := len(s.middlewares) - 1; i >= 0; i-- {
		finalHandler = s.middlewares[i](finalHandler)
	}

	s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		ctx := context.New(w, r)
		finalHandler(ctx)
	})
}

func (s *Server) Start() error {
	log.Printf("Axis server running on %s\n", s.addr)
	return http.ListenAndServe(s.addr, s.mux)
}
