package service

import (
	"GinChat/mapper"
	"GinChat/models"
	"GinChat/utils"
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserService struct {
	userMapper *mapper.UserMapper
}

func NewUserService(uM *mapper.UserMapper) *UserService {
	return &UserService{
		userMapper: uM,
	}
}
func (s *UserService) GetUserList(ctx context.Context) (*[]models.UserBasic, error) {
	var data []models.UserBasic
	err := s.userMapper.GetUserList(ctx, &data)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

func (s *UserService) Register(ctx context.Context, body *models.RegisterReq) (*models.UserBasic, error) {

	encode, err := utils.Encode(body.Password)
	if err != nil {
		return nil, err
	}
	userId := uuid.NewString()
	user := models.UserBasic{Name: body.Name, Password: encode, UserId: userId}
	err = s.userMapper.CreateUser(ctx, &user)
	//应对高并发
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, errors.New("用户已经存在")
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) Login(ctx context.Context, body *models.LoginReq) (*models.UserBasic, error) {

	user := models.UserBasic{}
	//根据userId查用户
	err := s.userMapper.SelectByUserId(ctx, body.UserId, &user)
	if err != nil {
		return nil, err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("用户不存在")
	}
	if !utils.Verify(user.Password, body.Password) {
		return nil, errors.New("密码错误")
	}
	return &user, nil
}
func (s *UserService) DeleteUser(ctx context.Context, userId string) error {
	return s.userMapper.DeleteByUserId(ctx, userId)

}

func (s *UserService) UpdateUser(ctx context.Context, body *models.UpdateReq, userId string) error {
	var exist bool
	err := s.userMapper.UserExistByUserId(ctx, userId, &exist)
	if err != nil {
		return err
	}
	if !exist {
		return errors.New("用户不存在")
	}
	return s.userMapper.UpdateByUserId(ctx, userId, body)
}

func (s *UserService) UserInfo(ctx context.Context, userId string) (models.UserBasic, error) {
	user := models.UserBasic{}
	err := s.userMapper.GetUserInfoByUserId(ctx, userId, &user)
	if err != nil {
		return user, err
	}
	return user, nil
}
