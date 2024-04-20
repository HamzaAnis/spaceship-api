package server

import (
	"github.com/HamzaAnis/spaceship-api/api"
	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
	"github.com/HamzaAnis/spaceship-api/pkg/logger"
)

var (
	log = logger.Logger(pb.SpaceshipService_ServiceDesc.ServiceName)
)

type spaceshipServerImpl struct {
	pb.SpaceshipServiceServer
	api api.SpaceShipAPI
}

func NewSpaceshipServer() pb.SpaceshipServiceServer {
	api := api.NewSpaceshipAPI()
	return &spaceshipServerImpl{
		api: api,
	}
}

// Assert that *spaceshipServerImpl satisfies the SpaceshipServiceServer interface
var _ pb.SpaceshipServiceServer = &spaceshipServerImpl{}
