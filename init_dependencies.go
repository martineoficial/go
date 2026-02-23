package main

import (
	"github.com/martineoficial/go.git/src/controller"
	"github.com/martineoficial/go.git/src/model/repository"
	"github.com/martineoficial/go.git/src/model/service"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func initDependencies(
	database *mongo.Database,
) controller.UserControllerInterface {
	repository := repository.NewUserRepository(database)
	service := service.NewUserDomainService(repository)
	return controller.NewUserControllerInterface(service)
}
