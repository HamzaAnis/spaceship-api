package transformers

import (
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

func ConvertSpaceshipToPb(spaceship *models.Spaceship) *pb.Spaceship {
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
	}
}

func ConvertSpaceshipsToPb(spaceships []*models.Spaceship) []*pb.Spaceship {
	var pbSpaceships []*pb.Spaceship
	for _, spaceship := range spaceships {
		pbSpaceship := ConvertSpaceshipToPb(spaceship)
		pbSpaceships = append(pbSpaceships, pbSpaceship)
	}
	return pbSpaceships
}
