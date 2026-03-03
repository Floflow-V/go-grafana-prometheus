package main

import (
	"log"

	"go-grafana-prometheus/internal/app"
)

// @title						go-grafana-prometheus
// @version					1.0
// @description				This is a sample API boilerplate with Chi.
// @BasePath					/api
// @schemes					http
// @securityDefinitions.apiKey	ApiKeyAuth
// @in							header
// @name						Authorization
// @description				JWT security accessToken. Please add it in the format "Bearer {AccessToken}" to authorize your requests.
func main() {
	application, err := app.New()
	if err != nil {
		log.Fatal(err)
	}

	if err := application.Run(); err != nil {
		log.Fatal(err)
	}

}
