package server

import (
	"context"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
)

func (u *spaceshipServerImpl) GetSpaceship(ctx context.Context, in *pb.GetSpaceshipRequest) (*pb.Spaceship, error) {
	return &pb.Spaceship{}, nil
}
