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
