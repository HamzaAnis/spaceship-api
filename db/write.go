package db

import (
	"context"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
)

func (d *spaceShipDBImpl) CreateSpaceship(ctx context.Context, spaceShip *pb.Spaceship) (int64, error) {
	query := `INSERT INTO Spaceships (name, class, crew, image, value, status) VALUES (?, ?, ?, ?, ?, ?)`
	result, err := d.db.ExecContext(ctx, query, spaceShip.Name, spaceShip.Class, spaceShip.Crew, spaceShip.Image, spaceShip.Value, spaceShip.Status)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (d *spaceShipDBImpl) CreateArmament(ctx context.Context, spaceshipID int64, armament *pb.Armament) error {
	query := `INSERT INTO Armament (spaceship_id, title, qty) VALUES (?, ?, ?)`
	_, err := d.db.ExecContext(ctx, query, spaceshipID, armament.Title, armament.Qty)
	if err != nil {
		return err
	}

	return nil
}

func (d *spaceShipDBImpl) CreateUserSpaceships(ctx context.Context, spaceshipID int64) error {
	userID := ctx.Value("userID").(int64)
	query := `INSERT INTO UserSpaceships (user_id, spaceship_id) VALUES (?, ?)`
	_, err := d.db.ExecContext(ctx, query, userID, spaceshipID)
	return err
}
