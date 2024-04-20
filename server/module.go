package server

import (
	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
	"github.com/HamzaAnis/spaceship-api/pkg/logger"
)

var (
	log = logger.Logger(pb.SpaceshipService_ServiceDesc.ServiceName)
)

type spaceshipServerImpl struct {
	pb.SpaceshipServiceServer
}

func NewSpaceshipServer() pb.SpaceshipServiceServer {
	return &spaceshipServerImpl{}
}

// Assert that *spaceshipServerImpl satisfies the SpaceshipServiceServer interface
var _ pb.SpaceshipServiceServer = &spaceshipServerImpl{}
