package validator

import (
	"errors"
	"fmt"

	pb "github.com/HamzaAnis/spaceship-api/gen/spaceship"
)

func ValidateSpaceshipRequest(request *pb.CreateSpaceshipRequest) error {
	var Errors []string
	if request == nil || request.GetSpaceship() == nil {
		Errors = append(Errors, "Invalid request: Spaceship data is required")
	} else {
		spaceship := request.GetSpaceship()
		Errors = validateSpaceshipFields(spaceship)

		for _, armament := range spaceship.Armament {
			err := ValidateArmament(armament)
			if err != nil {
				Errors = append(Errors, err.Error())
			}
		}
	}

	if len(Errors) > 0 {
		return errors.New(fmt.Sprintf("Validation errors: %v", Errors))
	}
	return nil
}

func ValidateArmament(armament *pb.Armament) error {
	var Errors []string

	if armament.Title == "" {
		Errors = append(Errors, "Invalid request: Armament title is required")
	}

	if armament.Qty <= 0 {
		Errors = append(Errors, "Invalid request: Armament quantity must be greater than 0")
	}

	if len(Errors) > 0 {
		return errors.New(fmt.Sprintf("Validation errors: %v", Errors))
	}
	return nil
}

func validateSpaceshipFields(spaceship *pb.Spaceship) []string {
	var Errors []string

	if spaceship.Name == "" {
		Errors = append(Errors, "Invalid request: Spaceship name is required")
	}

	if spaceship.Class == "" {
		Errors = append(Errors, "Invalid request: Spaceship class is required")
	}

	if spaceship.Crew <= 0 {
		Errors = append(Errors, "Invalid request: Spaceship crew must be greater than 0")
	}

	if spaceship.Image == "" {
		Errors = append(Errors, "Invalid request: Spaceship image is required")
	}

	if spaceship.Value <= 0 {
		Errors = append(Errors, "Invalid request: Spaceship value must be greater than 0")
	}

	if spaceship.Status == "" {
		Errors = append(Errors, "Invalid request: Spaceship status is required")
	}

	return Errors
}
