package main

import (
	"github.com/anurpriyanto/authentication-service/internal/api"
	"github.com/anurpriyanto/authentication-service/internal/config"
	"github.com/anurpriyanto/authentication-service/internal/connection"
	"github.com/anurpriyanto/authentication-service/internal/middleware"
	"github.com/anurpriyanto/authentication-service/internal/repository"
	"github.com/anurpriyanto/authentication-service/internal/service"
	"github.com/gofiber/fiber/v2"
)

func main() {

	globalConfiguration := config.Get()

	dbConnection := connection.GetDatabase(globalConfiguration.Database)

	accountRepository := repository.NewAccount(dbConnection)

	authService := service.NewAuthentication(globalConfiguration, accountRepository)
	signUpService := service.NewSignUp(globalConfiguration, accountRepository)
	authHandler := middleware.Authenticate(authService)

	app := fiber.New()

	api.NewAuth(app, authHandler, authService)
	api.NewSignUp(app, authHandler, signUpService)

	_ = app.Listen(globalConfiguration.Server.Host + ":" + globalConfiguration.Server.Port)
}
