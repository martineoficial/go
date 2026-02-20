package service

import (
	"github.com/martineoficial/go.git/src/configuration/logger"
	"github.com/martineoficial/go.git/src/configuration/rest_err"
	"github.com/martineoficial/go.git/src/model"
	"go.uber.org/zap"
)

func (ud *userDomainService) FindUser(string) (
	*model.UserDomainInterface,
	*rest_err.RestErr,
) {
	logger.Info("Init findUser model", zap.String("jouney", "findUser"))
	return nil, nil
}
