package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/martineoficial/go.git/src/configuration/logger"
	"github.com/martineoficial/go.git/src/configuration/validation"
	"github.com/martineoficial/go.git/src/controller/model/request"
	"github.com/martineoficial/go.git/src/model"
	"github.com/martineoficial/go.git/src/model/service"
	"go.uber.org/zap"
)

var (
	UserDomainInterface model.UserDomainInterface
)

func CreateUser(c *gin.Context) {
	logger.Info("Init CreateUser controller",
		zap.String("journey", "createUser"))

	var userRequest request.UserRequest

	if err := c.ShouldBindJSON(&userRequest); err != nil {
		logger.Error("Error trying to validate user info object", err)
		errRest := validation.ValidateUserError(err)

		c.JSON(errRest.Code, errRest)
		return
	}

	domain := model.NewUserDomain(
		userRequest.Email,
		userRequest.Password,
		userRequest.Name,
		userRequest.Age,
	)

	service := service.NewUserDomainService()

	if err := service.CreateUser(domain); err != nil {
		c.JSON(err.Code, err)
		return
	}

	logger.Info("User created successfully",
		zap.String("journey", "createUser"))

	c.JSON(http.StatusOK, domain.GetUser())
}
