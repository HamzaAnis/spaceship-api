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
	GetSpaceShip(context.Context, int64) (*models.Spaceship, error)
	GetSpaceShipArmaments(ctx context.Context, spaceShipID int64) ([]*models.Armament, error)
	GetSpaceShips(ctx context.Context, name string, class string, status string) ([]*models.Spaceship, error)
	CreateSpaceship(ctx context.Context, spaceShip *pb.Spaceship) (int64, error)
	CreateArmament(ctx context.Context, spaceshipID int64, armament *pb.Armament) error
	CreateUserSpaceships(ctx context.Context, spaceshipID int64) error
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
