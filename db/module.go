package db

import (
	"context"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"

	"github.com/HamzaAnis/spaceship-api/models"
	"github.com/HamzaAnis/spaceship-api/pkg/logger"
	"github.com/jmoiron/sqlx"
)

var (
	log = logger.Logger(pb.SpaceshipService_ServiceDesc.ServiceName)
)

type SpaceShipDB interface {
	GetUser(context.Context, int64) (*models.User, error)
}

type spaceShipDBImpl struct {
	db *sqlx.DB
}

func NewSpaceShipDB(db *sqlx.DB) SpaceShipDB {
	return &spaceShipDBImpl{
		db: db,
	}
}

// Assert that *spaceShipDBImpl satisfies the SpaceShipDB interface
var _ SpaceShipDB = &spaceShipDBImpl{}
