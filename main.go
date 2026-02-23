package main

import (
	"context"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/martineoficial/go.git/src/configuration/database/mongodb"
	"github.com/martineoficial/go.git/src/controller/routes"
)

func main() {
	// Tenta carregar o arquivo .env, mas NÃO mata a aplicação se ele não existir.
	// No Docker, as variáveis virão diretamente do sistema operacional.
	err := godotenv.Load()
	if err != nil {
		log.Println("Aviso: Arquivo .env não encontrado. Usando variáveis de ambiente do sistema.")
	}

	// Opcional: Validar se uma variável essencial existe antes de tentar conectar
	if os.Getenv("MONGODB_URL") == "" {
		log.Fatal("ERRO: A variável MONGODB_URL não foi definida!")
	}

	database, err := mongodb.NewMongoDBConnection(context.Background())
	if err != nil {
		log.Fatalf("Error trying to connect to database, error=%s \n", err.Error())
		return
	}

	userController := initDependencies(database)

	router := gin.Default()

	// Passamos o router diretamente para as rotas
	routes.InitRoutes(&router.RouterGroup, userController)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
