package server

import (
	"context"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
	"github.com/HamzaAnis/spaceship-api/transformers"
)

func (u *spaceshipServerImpl) ListSpaceships(ctx context.Context, in *pb.ListSpaceshipsRequest) (*pb.ListSpaceshipsResponse, error) {
	spaceShips, err := u.api.ListSpaceShips(ctx, in)
	if err != nil {
		return nil, err
	}

	return &pb.ListSpaceshipsResponse{Spaceships: transformers.ConvertSpaceshipsToPb(spaceShips)}, nil
}
