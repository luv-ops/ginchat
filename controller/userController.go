package controller

import (
	"GinChat/models"
	"GinChat/service"
	"GinChat/utils"
	"errors"
	"net/http"

	"github.com/asaskevich/govalidator/v12"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserController struct {
	userService *service.UserService
}
type IUserController interface {
	GetUserList(c *gin.Context)
	Login(c *gin.Context)
	Register(c *gin.Context)
	DeleteUser(c *gin.Context)
	UpdateUser(c *gin.Context)
	UserInfo(c *gin.Context)
}

func NewUserController(uS *service.UserService) *UserController {
	return &UserController{
		userService: uS,
	}
}

type EmptyData struct{}

// GetUserList
// @Tags 用户模块
// @Summary 获取用户列表
// @Success 200 {object} utils.Response{data=[]models.UserRes}
// @Router /user/list [get]
func (con *UserController) GetUserList(c *gin.Context) {

	data, err := con.userService.GetUserList(c.Request.Context())
	if err != nil {
		utils.Fail(c, 500, "删除失败")
		return
	}
	utils.Ok(c, data)
}

// Login
// @Tags 用户模块
// @Summary 登录
// @Param data body models.LoginReq true "登录参数"
// @Success 200 {object} utils.Response{data=models.UserRes}
// @Router /user/login [post]
func (con *UserController) Login(c *gin.Context) {
	body := models.LoginReq{}
	err := c.ShouldBindJSON(&body)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	user, err := con.userService.Login(c.Request.Context(), &body)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.Fail(c, 404, "用户不存在")
			return
		}
		utils.Fail(c, 400, err.Error())
		return
	}
	token, err := utils.GenerateToken(user.UserId)
	if err != nil {
		utils.Fail(c, 500, "token生成失败")
		return
	}
	res := models.UserRes{
		UserId: user.UserId,
		Avatar: user.Avatar,
		Name:   user.Name,
		Token:  "Bearer " + token,
	}
	utils.Ok(c, res)
}

// Register
// @Tags 用户模块
// @Summary 注册
// @Param data body models.RegisterReq true "登录参数"
// @Success 200 {object} utils.Response{data=EmptyData}
// @Router /user/register [post]
func (con *UserController) Register(c *gin.Context) {
	var body models.RegisterReq
	err := c.ShouldBindJSON(&body)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if body.Password != body.ConfirmPassword {
		utils.Fail(c, 400, "前后密码不一致")
		return
	}
	user, err := con.userService.Register(c.Request.Context(), &body)
	if err != nil {
		utils.Fail(c, 500, "注册失败")
		return
	}
	token, err := utils.GenerateToken(user.UserId)
	if err != nil {
		utils.Fail(c, 500, "token生成失败")
		return
	}
	res := models.UserRes{
		UserId: user.UserId,
		Avatar: user.Avatar,
		Name:   user.Name,
		Token:  "Bearer " + token,
	}
	utils.Ok(c, res)

}

// DeleteUser
// @Tags 用户模块
// @Summary 删除用户
// @Success 200 {object} utils.Response{data=EmptyData}
// @Router /user/delete [post]
func (con *UserController) DeleteUser(c *gin.Context) {
	userId, ok := c.Get("userId")
	if !ok {
		utils.Fail(c, http.StatusUnauthorized, "用户未登录")
		return
	}
	//类型断言
	err := con.userService.DeleteUser(c.Request.Context(), userId.(string))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Ok2(c, "删除用户成功")
}

// UpdateUser
// @Tags 用户模块
// @Summary 修改用户消息
// @Param data body models.UpdateReq true "修改参数"
// @Success 200 {object} utils.Response{data=EmptyData}
// @Router /user/update [post]
func (con *UserController) UpdateUser(c *gin.Context) {
	body := models.UpdateReq{}
	err := c.ShouldBindJSON(&body)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	if body.Email != "" && !govalidator.IsEmail(body.Email) {
		utils.Fail(c, 400, "邮箱格式错误")
		return
	}
	if body.Phone != "" && !utils.IsPhone(body.Phone) {
		utils.Fail(c, 400, "手机格式错误")
		return
	}
	userId, ok := c.Get("userId")
	if !ok {
		utils.Fail(c, http.StatusUnauthorized, "用户未登录")
		return
	}
	err = con.userService.UpdateUser(c.Request.Context(), &body, userId.(string))
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Ok2(c, "更新成功")
}

// UserInfo
// @Tags 用户模块
// @Summary 获取用户信息
// @Param userId query int true "用户ID"
// @Success 200 {object} utils.Response{data=[]models.UserRes}
// @Router /user/info [get]
func (con *UserController) UserInfo(c *gin.Context) {
	userId := c.Query("userId")
	if userId == "" {
		utils.Fail(c, 400, "参数错误")
		return
	}

	userInfo, err := con.userService.UserInfo(c.Request.Context(), userId)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Ok(c, userInfo)
}
