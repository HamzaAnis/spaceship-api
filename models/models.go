package models

import (
	"time"
)

type Timestamps struct {
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}

type User struct {
	UserID       int64  `db:"id"`
	Username     string `db:"username"`
	PasswordHash string `db:"password"`
	Timestamps
}

type Spaceship struct {
	SpaceshipID int32       `db:"id"`
	Name        string      `db:"name"`
	Class       string      `db:"class"`
	Crew        int32       `db:"crew"`
	Image       string      `db:"image"`
	Value       float64     `db:"value"`
	Status      string      `db:"status"`
	Armaments   []*Armament `db:"armaments"`
	Timestamps
}

type Armament struct {
	ArmamentID  int64  `db:"id"`
	SpaceshipID int32  `db:"spaceship_id"`
	Title       string `db:"title"`
	Qty         int32  `db:"qty"`
	Timestamps
}
