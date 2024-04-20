package server

import (
	"context"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
	"github.com/HamzaAnis/spaceship-api/models"
)

func convertArmamentsToPb(armaments []*models.Armament) []*pb.Armament {
	var pbArmaments []*pb.Armament
	for _, armament := range armaments {
		pbArmament := &pb.Armament{
			Title: armament.Title,
			Qty:   armament.Qty,
			Timestamps: &pb.Timestamps{
				CreatedAt: armament.CreatedAt.Unix(),
				UpdatedAt: armament.UpdatedAt.Unix(),
			},
		}
		pbArmaments = append(pbArmaments, pbArmament)
	}
	return pbArmaments
}

func (u *spaceshipServerImpl) GetSpaceship(ctx context.Context, in *pb.GetSpaceshipRequest) (*pb.Spaceship, error) {
	spaceship, err := u.api.GetSpaceship(ctx, int64(in.GetId()))
	if err != nil {
		return nil, err
	}
	return &pb.Spaceship{
		Id:       spaceship.SpaceshipID,
		Name:     spaceship.Name,
		Class:    spaceship.Class,
		Crew:     spaceship.Crew,
		Image:    spaceship.Image,
		Value:    spaceship.Value,
		Status:   spaceship.Status,
		Armament: convertArmamentsToPb(spaceship.Armaments),
		Timestamps: &pb.Timestamps{
			CreatedAt: spaceship.CreatedAt.Unix(),
			UpdatedAt: spaceship.UpdatedAt.Unix(),
		},
	}, nil
}
