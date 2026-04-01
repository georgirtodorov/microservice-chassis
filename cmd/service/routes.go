package main

import (
	"github.com/georgirtodorov/microservice-chassis/internal/server"
	"github.com/georgirtodorov/microservice-chassis/internal/service/routes"
)

func registerRoutes(srv *server.Server) {
	srv.RegisterRoutes(server.ServiceRoutes{
		Hello: routes.Hello,
	})
}
