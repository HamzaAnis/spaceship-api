package api

import (
	"context"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
)

func (u *spaceShipAPIImpl) CreateSpaceship(ctx context.Context, spaceShip *pb.Spaceship) (bool, error) {
	claims, err := u.jwt.VerifyToken(ctx)
	if err != nil {
		return false, err
	}
	ctx = context.WithValue(ctx, "userID", claims.UserID)

	newSpaceshipId, err := u.db.CreateSpaceship(ctx, spaceShip)
	if err != nil {
		log.Error("error in creating spaceship: %v", err)
		return false, err
	}

	for _, armament := range spaceShip.Armament {
		err := u.db.CreateArmament(ctx, newSpaceshipId, armament)
		if err != nil {
			log.Error("error in creating armament: %v", err)
			return false, err
		}
	}

	err = u.db.CreateUserSpaceships(ctx, newSpaceshipId)
	if err != nil {
		log.Error("error in creating user spaceship: %v", err)
		return false, err
	}
	return true, nil
}
