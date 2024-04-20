package db

import (
	"context"
	"database/sql"
	"errors"

	"github.com/HamzaAnis/spaceship-api/models"
)

func (d *spaceShipDBImpl) GetUser(ctx context.Context, userID int64) (*models.User, error) {
	var user models.User
	if err := d.db.Get(&user, `SELECT id, username from Users where id = ?`, userID); err != nil {
		if err != sql.ErrNoRows {
			log.Error(err)
			return nil, errors.New("user does not exist")
		}
		return nil, err
	}
	return &user, nil
}

func (d *spaceShipDBImpl) GetSpaceShip(ctx context.Context, spaceShipID int64) (*models.Spaceship, error) {
	var spaceShip models.Spaceship
	userID := ctx.Value("userID")
	query := `
		SELECT Spaceships.* 
		FROM UserSpaceships 
		JOIN Spaceships ON UserSpaceships.spaceship_id = Spaceships.id 
		WHERE UserSpaceships.user_id = ? 
		AND Spaceships.id = ? 
		AND Spaceships.deleted_at IS NULL
	`
	if err := d.db.Get(&spaceShip, query, userID, spaceShipID); err != nil {
		if err != sql.ErrNoRows {
			log.Error(err)
			return nil, errors.New("ship does not exist")
		}
		return nil, err
	}
	return &spaceShip, nil
}

func (d *spaceShipDBImpl) GetSpaceShipArmaments(ctx context.Context, spaceShipID int64) ([]*models.Armament, error) {
	var armaments []*models.Armament
	query := `
		SELECT Armament.* 
		FROM Armament
		WHERE Armament.spaceship_id = ? 
		AND Armament.deleted_at IS NULL
	`
	if err := d.db.Select(&armaments, query, spaceShipID); err != nil {
		if err != sql.ErrNoRows {
			log.Error(err)
			return nil, errors.New("armaments do not exist")
		}
		return nil, err
	}
	return armaments, nil
}

func (d *spaceShipDBImpl) GetSpaceShips(ctx context.Context, name string, class string, status string) ([]*models.Spaceship, error) {
	var spaceShips []*models.Spaceship
	userID := ctx.Value("userID")
	query := `
		SELECT Spaceships.* 
		FROM UserSpaceships 
		JOIN Spaceships ON UserSpaceships.spaceship_id = Spaceships.id 
		WHERE UserSpaceships.user_id = ? 
		AND Spaceships.deleted_at IS NULL
	`
	var args []interface{}
	args = append(args, userID)

	if name != "" {
		query += " AND Spaceships.name LIKE ?"
		args = append(args, "%"+name+"%")
	}
	if class != "" {
		query += " AND Spaceships.class LIKE ?"
		args = append(args, "%"+class+"%")
	}
	if status != "" {
		query += " AND Spaceships.status LIKE ?"
		args = append(args, "%"+status+"%")
	}

	if err := d.db.Select(&spaceShips, query, args...); err != nil {
		if err != sql.ErrNoRows {
			log.Error(err)
			return nil, errors.New("ships do not exist")
		}
		return nil, err
	}
	return spaceShips, nil
}
