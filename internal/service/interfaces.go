package service

import (
	"context"
	"errors"
	"photo-viewer-server/internal/lib/signer"
	"photo-viewer-server/internal/realtime"
	"photo-viewer-server/internal/storage/entity"
	"time"

	"github.com/google/uuid"
)

type StoredPhotoType string

const (
	PhotoSizeSmall  StoredPhotoType = "small"
	PhotoSizeMedium StoredPhotoType = "medium"
	PhotoSizeRaw    StoredPhotoType = "raw"
)

var (
	ErrInvalidPhotoSize    = errors.New("invalid photo size")
	ErrPhotoNotFound       = errors.New("photo not found")
	ErrPhotoIsNotPermitted = errors.New("photo is not permitted")

	ErrTagDoesNotExists = errors.New("tag doesn't exists")
	ErrTagAlreadyExists = errors.New("tag already exists")

	ErrCollectionAlreadyExists  = errors.New("collection already exists")
	ErrCollectionNotFound       = errors.New("collection not found")
	ErrCollectionIsNotPermitted = errors.New("collection is not permitted")

	ErrCollectionActionIsNotPermitted = errors.New("collection action is not permitted")
	ErrPhotoInCollectionAlreadyExists = errors.New("photo in collection already exists")

	ErrUserNotFound              = errors.New("user already exists")
	ErrUserExists                = errors.New("user already exists")
	ErrUserPasswordTooShort      = errors.New("password too short")
	ErrUserInvalidAuthentication = errors.New("invalid user authentication")
	ErrUserInvalidAuthorization  = errors.New("invalid user authorization")
	ErrUserIsNotActive           = errors.New("user is not active")
	ErrUserQuotaIsNotEnough      = errors.New("quota is not enough")

	ErrSessionNotFound = errors.New("session not found")
	ErrForbidden       = errors.New("forbidden")

	ErrOperationIsNotPermitted = errors.New("operation is not permitted")

	ErrAccessLinkNotFound      = errors.New("not found")
	ErrAccessLinkAlreadyExists = errors.New("access link already exists")
)

type Healthchecker interface {
	Name() string
	Ping(ctx context.Context) error
}

type PhotoRepo interface {
	SavePhoto(ctx context.Context, photo *entity.Photo) (uuid.UUID, error)
	GetAllPhotos(ctx context.Context, userUuid *uuid.UUID, limit, skip int) ([]entity.Photo, int, error)
	GetPhotosByOwner(ctx context.Context, ownerUuid uuid.UUID, userUuid *uuid.UUID, limit, skip int) ([]entity.Photo, int, error)
	GetAllPhotosByOwner(ctx context.Context, ownerUuid uuid.UUID, userUuid *uuid.UUID, limit, skip int) ([]entity.Photo, int, error)
	GetPhoto(ctx context.Context, photoUuid uuid.UUID, userUuid *uuid.UUID) (*entity.Photo, error)
	DeletePhoto(ctx context.Context, uuid uuid.UUID, ownerUuid uuid.UUID) error
	UpdatePhoto(ctx context.Context, uuid uuid.UUID, ownerUuid uuid.UUID, fields map[string]any) error
	LikePhoto(ctx context.Context, userUuid, photoUuid uuid.UUID) error
	UnlikePhoto(ctx context.Context, userUuid, photoUuid uuid.UUID) error
	GetPhotosByIDs(ctx context.Context, ids []uuid.UUID, userUuid *uuid.UUID) ([]entity.Photo, error)
}

type TagRepo interface {
	SaveTag(ctx context.Context, tag *entity.Tag) (uuid.UUID, error)
	GetTag(ctx context.Context, uuid uuid.UUID) (*entity.Tag, error)
	GetAllTags(ctx context.Context) ([]entity.Tag, error)
	GetTagsByPhoto(ctx context.Context, photoUuid uuid.UUID) ([]entity.Tag, error)
	GetTagByName(ctx context.Context, tagName string) (*entity.Tag, error)
	DeleteTag(ctx context.Context, tagUuid uuid.UUID) error
}

type FileRepo interface {
	SaveFile(ctx context.Context, bucketName string, objectName string, data []byte, contentType string) (string, error)
	GetFile(ctx context.Context, bucketName string, objectName string) ([]byte, string, error)
	DeleteFile(ctx context.Context, bucketName string, objectName string) error
	CreateBucket(ctx context.Context, bucketName string) error
}

type CollectionRepo interface {
	SaveCollection(ctx context.Context, collection *entity.Collection) (uuid.UUID, error)
	GetCollection(ctx context.Context, collectionUuid uuid.UUID) (*entity.Collection, error)

	GetAllCollections(ctx context.Context) ([]entity.Collection, error)
	GetCollectionsByOwner(ctx context.Context, ownerUuid uuid.UUID) ([]entity.Collection, error)

	GetAllPermittedCollections(ctx context.Context, userUuid uuid.UUID) ([]entity.Collection, error)
	GetAllPermittedCollectionsByOwner(ctx context.Context, userUuid, ownerUuid uuid.UUID) ([]entity.Collection, error) // TODO: change interface to just get self collections

	DeleteCollection(ctx context.Context, collectionUuid, ownerUuid uuid.UUID) error
	AddPhotoToCollection(ctx context.Context, collectionUuid, photoUuid uuid.UUID) error
	RemovePhotoFromCollection(ctx context.Context, collectionUuid, photoUuid uuid.UUID) error
}

type UserRepo interface {
	CreateUser(ctx context.Context, user *entity.User) (uuid.UUID, error)
	GetUserByUuid(ctx context.Context, uuid uuid.UUID) (*entity.User, error)
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
	GetUserByLogin(ctx context.Context, login string) (*entity.User, error)
	GetUnverifiedUserByLogin(ctx context.Context, login string) (*entity.User, error)
	DeleteUser(ctx context.Context, uuid uuid.UUID) error
	ActivateUser(ctx context.Context, uuid uuid.UUID) error
	DecrementPhotosQuotaByUuid(ctx context.Context, uuid uuid.UUID) error
	DecrementCollectionsQuotaByUuid(ctx context.Context, uuid uuid.UUID) error
}

type AdminUserRepo interface {
	GetAllUsers(ctx context.Context) ([]entity.User, error)
	UpdateUser(ctx context.Context, uuid uuid.UUID, fields map[string]any) error
}

type AccessRepo interface {
	GetValidAccessLinkByPhotoUuid(ctx context.Context, photoUuid uuid.UUID) (*entity.PhotoAccessLink, error)
	IsUserCanAccessPhotoByUuid(ctx context.Context, photoUuid uuid.UUID, userUuid uuid.UUID) (bool, error)
	GetValidAccessLinkByCollectionUuid(ctx context.Context, collectionUuid uuid.UUID) (*entity.CollectionAccessLink, error)
	IsUserCanAccessCollectionByUuid(ctx context.Context, collectionUuid uuid.UUID, userUuid uuid.UUID) (bool, error)
	SavePhotoAccessLink(ctx context.Context, accessLink *entity.PhotoAccessLink) error
	SaveCollectionAccessLink(ctx context.Context, accessLink *entity.CollectionAccessLink) error
	DeleteAccessLinkByPhotoUuid(ctx context.Context, photoUuid uuid.UUID) error
	DeleteAccessLinkByCollectionUuid(ctx context.Context, collectionUuid uuid.UUID) error
}

type ImageProcessor interface {
	ResizeAndCompress(ctx context.Context, rawImage []byte, maxWidth, maxHeight int, quality int) ([]byte, error)
}

type PhotoFileAccessSigner interface {
	Sign(photoUuid, ownerUuid uuid.UUID, photoRaw, photoMedium, photoSmall string) (string, error)
	Validate(token string, expectedPhotoUuid uuid.UUID) (*signer.FileKeyPayload, error)
}

type SessionRepo interface {
	SaveSession(ctx context.Context, refreshToken *entity.Session) (uuid.UUID, error)
	GetValidSessionByUuid(ctx context.Context, session uuid.UUID) (*entity.Session, error)
	RevokeSessionByUuid(ctx context.Context, sessionUuid uuid.UUID) error
}

type VerificationCodeRepo interface {
	SaveVerificationCode(ctx context.Context, verificationCode *entity.VerificationCode) error
	DeleteAllVerificationCodesByUserUuid(ctx context.Context, userUuid uuid.UUID) error
	GetValidVerificationCodeByUserUuid(ctx context.Context, userUuid uuid.UUID) (*entity.VerificationCode, error)
}

type WSHub interface {
	Broadcast(event *realtime.Event) error
}

type RecommendationClient interface {
	GetRecommendations(ctx context.Context, mlUserId *uuid.UUID, offset uint64, limit uint32) ([]uuid.UUID, int, error)
}

type EventRepository interface {
	CreateEvents(ctx context.Context, events []entity.Event) error
}

type AccessLinkRequest struct {
	ExpiresDuration time.Duration `json:"expires_duration" swaggertype:"integer" validate:"required"`
}
