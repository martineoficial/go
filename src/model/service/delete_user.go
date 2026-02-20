package service

import (
	"github.com/martineoficial/go.git/src/configuration/logger"
	"github.com/martineoficial/go.git/src/configuration/rest_err"
	"go.uber.org/zap"
)

func (ud *userDomainService) DeleteUser(string) *rest_err.RestErr {
	logger.Info("Init deleteUser model", zap.String("jouney", "deleteUser"))
	return nil
}
