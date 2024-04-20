package api

import (
	"context"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
)

func (u *spaceShipAPIImpl) ListSpaceShips(ctx context.Context, in *pb.ListSpaceshipsRequest) ([]*pb.Spaceship, error) {
	claims, err := u.jwt.VerifyToken(ctx)
	if err != nil {
		return nil, err
	}
	ctx = context.WithValue(ctx, "userID", claims.UserID)
	return nil, nil
}
