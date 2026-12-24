package mapper

import (
	"GinChat/models"
	"context"

	"gorm.io/gorm"
)

type UserMapper struct {
	db *gorm.DB
}

func NewUserMapper(db *gorm.DB) *UserMapper {
	return &UserMapper{
		db: db,
	}
}

func (m *UserMapper) GetUserList(ctx context.Context, data *[]models.UserBasic) error {
	return m.db.WithContext(ctx).Find(data).Error

}
func (m *UserMapper) CreateUser(ctx context.Context, user *models.UserBasic) error {
	return m.db.WithContext(ctx).Create(user).Error
}

func (m *UserMapper) UserExistByUserId(ctx context.Context, userId string, exist *bool) error {
	return m.db.WithContext(ctx).Raw("select exists(select 1 from user_basic where user_id = ?)", userId).Scan(exist).Error
}
func (m *UserMapper) SelectByUserId(ctx context.Context, userId string, user *models.UserBasic) error {
	return m.db.WithContext(ctx).Take(user, "user_id = ?", userId).Error
}

func (m *UserMapper) DeleteByUserId(ctx context.Context, userId string) error {
	return m.db.WithContext(ctx).Delete(&models.UserBasic{}, "user_id = ?", userId).Error
}

func (m *UserMapper) UpdateByUserId(ctx context.Context, userId string, body *models.UpdateReq) error {
	return m.db.WithContext(ctx).Model(&models.UserBasic{UserId: userId}).UpdateColumns(body).Error
}
func (m *UserMapper) GetUserInfoByUserId(ctx context.Context, userId string, user *models.UserBasic, columns ...string) error {
	if len(columns) != 0 {
		return m.db.WithContext(ctx).Select(columns).Take(user, "user_id = ?", userId).Error
	}
	return m.db.WithContext(ctx).Take(user, "user_id = ?", userId).Error
}
