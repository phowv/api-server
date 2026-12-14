package realtime

type Event struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

type PhotoLikesPayload struct {
	PhotoUUID  string `json:"photoUuid"`
	LikesCount int64  `json:"likesCount"`
}

const EventPhotoLikesUpdated = "photo.likes.updated"
