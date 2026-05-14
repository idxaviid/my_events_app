package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "rest-api-in-gin/docs"
	adapthttp "rest-api-in-gin/internal/adapter/http"
	"rest-api-in-gin/internal/adapter/sqlite"
	appattendee "rest-api-in-gin/internal/application/attendee"
	appauth "rest-api-in-gin/internal/application/auth"
	appevent "rest-api-in-gin/internal/application/event"
	appuser "rest-api-in-gin/internal/application/user"
	apirouter "rest-api-in-gin/internal/api/http"
	"rest-api-in-gin/internal/env"

	_ "github.com/joho/godotenv/autoload"
	_ "github.com/mattn/go-sqlite3"
)

// @title						Go Gin Rest API
// @version					1.0
// @description				A rest API in Go using Gin framework.
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Enter your bearer token in the format **Bearer <token>**

type application struct {
	port    int
	handler http.Handler
}

func main() {
	db, err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	jwtSecret := env.GetEnvString("JWT_SECRET", "some-secret-1213123")

	userRepo := sqlite.NewUserRepo(db)
	eventRepo := sqlite.NewEventRepo(db)
	attendeeRepo := sqlite.NewAttendeeRepo(db)

	userSvc := appuser.NewService(userRepo)
	eventSvc := appevent.NewService(eventRepo)
	attendeeSvc := appattendee.NewService(attendeeRepo, eventRepo, userRepo)
	authSvc := appauth.NewService(userSvc, jwtSecret)

	authHandler := adapthttp.NewAuthHandler(authSvc, userSvc)
	userHandler := adapthttp.NewUserHandler(userSvc)
	eventHandler := adapthttp.NewEventHandler(eventSvc, attendeeSvc)
	middleware := adapthttp.NewMiddleware(userSvc, jwtSecret)

	app := &application{
		port:    env.GetEnvInt("PORT", 8080),
		handler: apirouter.New(authHandler, userHandler, eventHandler, middleware),
	}

	if err := app.serve(); err != nil {
		log.Fatal(err)
	}
}
