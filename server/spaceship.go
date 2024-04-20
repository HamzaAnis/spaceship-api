package server

import (
	"context"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
	"github.com/HamzaAnis/spaceship-api/transformers"
)

func (u *spaceshipServerImpl) GetSpaceship(ctx context.Context, in *pb.GetSpaceshipRequest) (*pb.Spaceship, error) {
	spaceship, err := u.api.GetSpaceship(ctx, int64(in.GetId()))
	if err != nil {
		return nil, err
	}
	return transformers.ConvertSpaceshipToPb(spaceship), nil
}
