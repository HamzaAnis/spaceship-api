package api

import (
	"context"
	"os"

	"github.com/HamzaAnis/platform/pkg/jwt"
	"github.com/HamzaAnis/spaceship-api/db"
	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
	"github.com/HamzaAnis/spaceship-api/models"
	"github.com/HamzaAnis/spaceship-api/pkg/logger"
	"github.com/HamzaAnis/spaceship-api/pkg/mysql"
)

var (
	log = logger.Logger(pb.SpaceshipService_ServiceDesc.ServiceName)
)

type SpaceShipAPI interface {
	Login(ctx context.Context, userID int64) (*string, error)
	GetSpaceship(ctx context.Context, spaceShipID int64) (*models.Spaceship, error)
	ListSpaceShips(context.Context, *pb.ListSpaceshipsRequest) ([]*models.Spaceship, error)
	CreateSpaceship(ctx context.Context, in *pb.Spaceship) (bool, error)
}

type spaceShipAPIImpl struct {
	db  db.SpaceShipDB
	jwt jwt.JWT
}

func NewSpaceshipAPI() SpaceShipAPI {
	return &spaceShipAPIImpl{
		db:  db.NewSpaceShipDB(mysql.NewMySQL().GetDB()),
		jwt: jwt.NewJWT(os.Getenv("JWT_SECRET")),
	}
}

// Assert that *spaceShipAPIImpl satisfies the SpaceShipAPI interface
var _ SpaceShipAPI = &spaceShipAPIImpl{}
