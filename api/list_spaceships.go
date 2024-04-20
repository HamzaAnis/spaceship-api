package api

import (
	"context"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
	"github.com/HamzaAnis/spaceship-api/models"
)

func (u *spaceShipAPIImpl) ListSpaceShips(ctx context.Context, in *pb.ListSpaceshipsRequest) ([]*models.Spaceship, error) {
	claims, err := u.jwt.VerifyToken(ctx)
	if err != nil {
		return nil, err
	}
	ctx = context.WithValue(ctx, "userID", claims.UserID)
	spaceShips, err := u.db.GetSpaceShips(ctx, in.GetName(), in.GetClass(), in.GetStatus())
	if err != nil {
		log.Error("error in getting spaceships: %v", err)
		return nil, err
	}
	for _, spaceship := range spaceShips {
		armaments, err := u.db.GetSpaceShipArmaments(ctx, int64(spaceship.SpaceshipID))
		if err != nil {
			log.Error("error in getting spaceship armaments: %v", err)
			return nil, err
		}
		spaceship.Armaments = armaments
	}
	return spaceShips, nil
}
