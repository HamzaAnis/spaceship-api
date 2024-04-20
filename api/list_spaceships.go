package api

import (
	"context"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
)

func (u *spaceShipAPIImpl) ListSpaceShips(ctx context.Context, in *pb.ListSpaceshipsRequest) ([]*pb.Spaceship, error) {
	return nil, nil
}
