package server

import (
	"context"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
	"github.com/HamzaAnis/spaceship-api/validator"
)

func (u *spaceshipServerImpl) CreateSpaceship(ctx context.Context, in *pb.CreateSpaceshipRequest) (*pb.CreateSpaceshipResponse, error) {
	if err := validator.ValidateSpaceshipRequest(in); err != nil {
		return nil, err
	}

	isSucess, err := u.api.CreateSpaceship(ctx, in.GetSpaceship())

	if err != nil {
		return nil, err
	}
	return &pb.CreateSpaceshipResponse{Success: isSucess}, nil
}
