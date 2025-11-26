package main

import (
	"family-accounting/internal/config"
	"family-accounting/internal/controller"
	"family-accounting/internal/repository"
	"family-accounting/internal/router"
	"family-accounting/internal/service"
	"fmt"
	"log"
	"net/http"
)

func main() {
	conf, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
	sheetsRepo, err := repository.New(
		"google.json",
		"1cAi5-L7uAbs0AvBWHOcdwzs3wV9qdNLBVEji3zufFHY",
		1692403018,
	)
	if err != nil {
		log.Fatal("can't initialize google sheets repository", err)
	}
	usersRepo, err := repository.NewUsersRepository(conf)
	if err != nil {
		log.Fatal("can't initialize users repository", err)
	}
	authService := service.NewAuthService(conf, usersRepo)
	savingsService := service.NewTotalSavingsService(sheetsRepo)
	trxService := service.NewTransactionsService(sheetsRepo, savingsService.InvalidateCache)

	authController := controller.NewAuthController(authService)
	savingsController := controller.NewTotalSavingsController(savingsService)
	trxController := controller.NewTransactionsController(trxService)

	rt := router.NewRouter(trxController, savingsController, authController)

	http.ListenAndServe(fmt.Sprintf(":%d", conf.Server.Port), rt)
}
