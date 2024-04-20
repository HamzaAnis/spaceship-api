package api

import (
	"context"

	"github.com/HamzaAnis/spaceship-api/models"
)

func (u *spaceShipAPIImpl) GetSpaceship(ctx context.Context, spaceShipID int64) (*models.Spaceship, error) {
	claims, err := u.jwt.VerifyToken(ctx)
	if err != nil {
		return nil, err
	}
	ctx = context.WithValue(ctx, "userID", claims.UserID)

	spaceShip, err := u.db.GetSpaceShip(ctx, spaceShipID)
	if err != nil {
		log.Error("error in getting spaceship: %v", err)
		return nil, err
	}

	armaments, err := u.db.GetSpaceShipArmaments(ctx, spaceShipID)
	if err != nil {
		log.Error("error in getting spaceship armaments: %v", err)
		return nil, err
	}
	spaceShip.Armaments = armaments

	return spaceShip, nil
}
