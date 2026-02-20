package service

import (
	"github.com/martineoficial/go.git/src/configuration/logger"
	"github.com/martineoficial/go.git/src/configuration/rest_err"
	"github.com/martineoficial/go.git/src/model"
	"go.uber.org/zap"
)

func (ud *userDomainService) UpdateUser(
	userId string,
	userDomain model.UserDomainInterface,
) *rest_err.RestErr {
	logger.Info("Init updateUser model", zap.String("jouney", "updateUser"))
	return nil
}
