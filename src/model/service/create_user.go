package service

import (
	"github.com/martineoficial/go.git/src/configuration/logger"
	"github.com/martineoficial/go.git/src/configuration/rest_err"
	"github.com/martineoficial/go.git/src/model"
	"go.uber.org/zap"
)

func (ud *userDomainService) CreateUser(
	userDomain model.UserDomainInterface,
) *rest_err.RestErr {
	logger.Info("Init createUser model", zap.String("jouney", "createUser"))

	userDomain.EncryptPassword()

	return nil
}
