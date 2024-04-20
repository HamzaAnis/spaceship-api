package api

import (
	"context"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
	"github.com/HamzaAnis/spaceship-api/pkg/logger"
)

var (
	log = logger.Logger(pb.SpaceshipService_ServiceDesc.ServiceName)
)

type SpaceShipAPI interface {
	GetSpaceship(context.Context) (*pb.Spaceship, error)
	ListSpaceShips(context.Context, *pb.ListSpaceshipsRequest) ([]*pb.Spaceship, error)
}

type spaceShipAPIImpl struct {
}

func NewSpaceshipAPI() SpaceShipAPI {
	return &spaceShipAPIImpl{}
}

// Assert that *spaceShipAPIImpl satisfies the SpaceShipAPI interface
var _ SpaceShipAPI = &spaceShipAPIImpl{}
