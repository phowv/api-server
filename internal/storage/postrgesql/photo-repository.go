package postrgesql

import (
	"context"
	"errors"
	"fmt"
	"photo-viewer-server/internal/storage"
	"photo-viewer-server/internal/storage/entity"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PhotoRepository struct {
	*Storage
}

func NewPhotoRepository(st *Storage) *PhotoRepository {
	return &PhotoRepository{Storage: st}
}

func (s *PhotoRepository) SavePhoto(ctx context.Context, photo *entity.Photo) (uuid.UUID, error) {
	err := s.getDB(ctx).Omit("Tags").Create(photo).Error

	if err != nil {
		return uuid.Nil, fmt.Errorf("error persist photo entity: %w", err)
	}

	if len(photo.Tags) > 0 {
		photoTagEntities := make([]entity.PhotoTagEntity, len(photo.Tags))

		for i, tag := range photo.Tags {
			photoTagEntities[i] = entity.PhotoTagEntity{
				PhotoUuid: photo.PhotoUuid,
				TagUuid:   tag.TagUuid,
			}
		}

		err = s.getDB(ctx).Table(entity.PhotoTagEntity{}.TableName()).Create(&photoTagEntities).Error

		if err != nil {
			if errors.Is(err, gorm.ErrForeignKeyViolated) {
				return uuid.Nil, storage.ErrTagNotFound
			}

			return uuid.Nil, fmt.Errorf("error add relation photo with tag: %w", err)
		}
	}

	return photo.PhotoUuid, nil
}

func (s *PhotoRepository) GetPhoto(ctx context.Context, photoUuid uuid.UUID, userUuid *uuid.UUID) (*entity.Photo, error) {
	var photo entity.Photo

	query := s.getDB(ctx).
		Model(&entity.Photo{}).
		Where("photo.photo_uuid = ?", photoUuid)

	err := s.withLikes(query, userUuid).
		Preload("Tags").
		First(&photo).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, storage.ErrPhotoNotFound
		}

		return nil, fmt.Errorf("error get photo: %w", err)
	}

	return &photo, nil
}

func (s *PhotoRepository) GetAllPhotos(ctx context.Context, userUuid *uuid.UUID, limit, skip int) ([]entity.Photo, int, error) {
	query := s.getDB(ctx).
		Model(&entity.Photo{}).
		Where("access_level = ?", "public")

	return s.getPaginatedPhotos(query, userUuid, limit, skip)
}

func (s *PhotoRepository) GetPhotosByIDs(ctx context.Context, ids []uuid.UUID, userUuid *uuid.UUID) ([]entity.Photo, error) {
	photos := make([]entity.Photo, 0, len(ids))

	if len(ids) == 0 {
		return photos, nil
	}

	query := s.getDB(ctx).
		Model(&entity.Photo{}).
		Where("access_level = ?", "public").
		Where("photo_uuid IN ?", ids)

	err := s.withLikes(query, userUuid).
		Clauses(clause.OrderBy{
			Expression: clause.Expr{
				SQL:  "array_position(?::uuid[], photo_uuid)",
				Vars: []any{pq.Array(ids)},
			},
		}).
		Find(&photos).Error

	if err != nil {
		return nil, fmt.Errorf("error get photos by ids: %w", err)
	}

	return photos, nil
}

func (s *PhotoRepository) GetPhotosByOwner(ctx context.Context, ownerUuid uuid.UUID, userUuid *uuid.UUID, limit, skip int) ([]entity.Photo, int, error) {
	query := s.getDB(ctx).
		Model(&entity.Photo{}).
		Where("access_level = ?", "public").
		Where("owner_uuid = ?", ownerUuid)

	return s.getPaginatedPhotos(query, userUuid, limit, skip)
}

func (s *PhotoRepository) GetAllPhotosByOwner(ctx context.Context, ownerUuid uuid.UUID, userUuid *uuid.UUID, limit, skip int) ([]entity.Photo, int, error) {
	query := s.getDB(ctx).
		Model(&entity.Photo{}).
		Where("owner_uuid = ?", ownerUuid)

	return s.getPaginatedPhotos(query, userUuid, limit, skip)
}

func (s *PhotoRepository) DeletePhoto(ctx context.Context, uuid uuid.UUID, ownerUuid uuid.UUID) error {
	res := s.getDB(ctx).Where("owner_uuid = ?", ownerUuid).Delete(entity.Photo{}, uuid)

	if res.Error != nil {
		return fmt.Errorf("error delete photo: %w", res.Error)
	}

	if res.RowsAffected == 0 {
		return storage.ErrPhotoNotFound
	}

	return nil
}

func (s *PhotoRepository) UpdatePhoto(ctx context.Context, uuid uuid.UUID, ownerUuid uuid.UUID, fields map[string]any) error {
	res := s.getDB(ctx).Model(&entity.Photo{}).Where("photo_uuid = ?", uuid).Where("owner_uuid = ?", ownerUuid).Updates(fields)

	if res.Error != nil {
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			return storage.ErrPhotoNotFound
		}

		return fmt.Errorf("error update photo: %w", res.Error)
	}

	if res.RowsAffected == 0 {
		return storage.ErrPhotoNotFound
	}

	return nil
}

func (s *PhotoRepository) LikePhoto(ctx context.Context, userUuid, photoUuid uuid.UUID) error {
	like := entity.PhotoLike{
		UserUUID:  userUuid,
		PhotoUUID: photoUuid,
	}

	err := s.getDB(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&like).Error

	if err != nil {
		return fmt.Errorf("error like photo: %w", err)
	}

	return nil
}

func (s *PhotoRepository) UnlikePhoto(ctx context.Context, userUuid, photoUuid uuid.UUID) error {
	err := s.getDB(ctx).
		Where("user_uuid = ?", userUuid).
		Where("photo_uuid = ?", photoUuid).
		Delete(&entity.PhotoLike{}).Error

	if err != nil {
		return fmt.Errorf("error unlike photo: %w", err)
	}

	return nil
}

func (s *PhotoRepository) SaveTag(ctx context.Context, tag *entity.Tag) (uuid.UUID, error) {
	err := s.getDB(ctx).Create(tag).Error

	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return uuid.Nil, storage.ErrTagAlreadyExists
		}

		return uuid.Nil, fmt.Errorf("error persist tag entity: %w", err)
	}

	return tag.TagUuid, nil
}

func (s *PhotoRepository) GetTag(ctx context.Context, tagUuid uuid.UUID) (*entity.Tag, error) {
	var tag entity.Tag

	err := s.getDB(ctx).First(&tag, tagUuid).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, storage.ErrPhotoNotFound
		}

		return nil, fmt.Errorf("error get tag: %w", err)
	}

	return &tag, nil
}

func (s *PhotoRepository) DeleteTag(ctx context.Context, tagUuid uuid.UUID) error {
	res := s.db.Delete(entity.Tag{}, tagUuid)

	if res.Error != nil {
		return fmt.Errorf("error delete tag: %w", res.Error)
	}

	if res.RowsAffected == 0 {
		return storage.ErrTagNotFound
	}

	return nil
}

func (s *PhotoRepository) GetAllTags(ctx context.Context) ([]entity.Tag, error) {
	var tags []entity.Tag

	err := s.getDB(ctx).Find(&tags).Error

	if err != nil {
		return nil, fmt.Errorf("error get tags: %w", err)
	}

	return tags, nil
}

func (s *PhotoRepository) GetTagsByPhoto(ctx context.Context, photoUuid uuid.UUID) ([]entity.Tag, error) {
	var tags []entity.Tag

	err := s.getDB(ctx).Joins("JOIN photo.photo_tags ON photo_tags.tag_uuid = tag.tag_uuid").Where("photo_tags.photo_uuid = ?", photoUuid).Find(&tags).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, storage.ErrPhotoNotFound
		}

		return nil, fmt.Errorf("error get tags by photo uuid: %w", err)
	}

	return tags, nil
}

func (s *PhotoRepository) GetTagByName(ctx context.Context, tagName string) (*entity.Tag, error) {
	var tag entity.Tag

	err := s.getDB(ctx).Where("tag_name = ?", tagName).First(&tag).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, storage.ErrPhotoNotFound
		}

		return nil, fmt.Errorf("error get tag by name: %w", err)
	}

	return &tag, nil
}

func (s *PhotoRepository) getPaginatedPhotos(query *gorm.DB, userUuid *uuid.UUID, limit, skip int) ([]entity.Photo, int, error) {
	photos := make([]entity.Photo, 0)
	var total int64

	err := query.Session(&gorm.Session{}).
		Count(&total).Error

	if err != nil {
		return nil, 0, fmt.Errorf("error count photos: %w", err)
	}

	err = s.withLikes(query.Session(&gorm.Session{}), userUuid).
		Preload("Tags").
		Order("created_at DESC").
		Order("photo_uuid DESC").
		Limit(limit).
		Offset(skip).
		Find(&photos).Error

	if err != nil {
		return nil, 0, fmt.Errorf("error get photos: %w", err)
	}

	return photos, int(total), nil
}

func (s *PhotoRepository) withLikes(query *gorm.DB, userUuid *uuid.UUID) *gorm.DB {
	return query.Select(`
		photo.*,
		(
			SELECT COUNT(*)
			FROM photo.photo_likes AS pl
			WHERE pl.photo_uuid = photo.photo_uuid
		) AS likes_count,
		EXISTS (
			SELECT 1
			FROM photo.photo_likes AS pl
			WHERE pl.photo_uuid = photo.photo_uuid
				AND pl.user_uuid = ?
		) AS is_liked
	`, userUuid)
}
