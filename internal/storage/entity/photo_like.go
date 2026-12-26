package entity

import (
	"time"

	"github.com/google/uuid"
)

type PhotoLike struct {
	UserUUID  uuid.UUID `gorm:"column:user_uuid;type:uuid;primaryKey"`
	PhotoUUID uuid.UUID `gorm:"column:photo_uuid;type:uuid;primaryKey"`
	CreatedAt time.Time
}

func (PhotoLike) TableName() string {
	return "photo.photo_likes"
}
