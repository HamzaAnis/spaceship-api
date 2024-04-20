package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
	"google.golang.org/grpc"

	"github.com/HamzaAnis/spaceship-api/pkg/config"
	"github.com/HamzaAnis/spaceship-api/pkg/logger"
	"github.com/HamzaAnis/spaceship-api/server"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

var (
	log = logger.Logger("main")
)

func init() {
	err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	addr := fmt.Sprintf(":%v", config.Cfg.ServerPort)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()

	serverImpl := server.NewSpaceshipServer()

	pb.RegisterSpaceshipServiceServer(s, serverImpl)

	grpcMux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithInsecure()}
	// Register gRPC-Gateway with the ServeMux
	err = pb.RegisterSpaceshipServiceHandlerFromEndpoint(context.Background(), grpcMux, addr, opts)
	if err != nil {
		log.Fatalf("err: %v", err)
	}

	httpServer := &http.Server{
		Handler: h2c.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ProtoMajor == 2 && strings.Contains(r.Header.Get("Content-Type"), "application/grpc") {
				s.ServeHTTP(w, r)
			} else {
				grpcMux.ServeHTTP(w, r)
			}
		}), &http2.Server{}),
	}

	log.Infof("Server started on port %v", config.Cfg.ServerPort)

	if err := httpServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
