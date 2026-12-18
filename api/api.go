package api

import (
	"sebtitle/auth"
	"sebtitle/game"
	"time"

	"github.com/ElementalMP4/loggerino/log"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/static"
)

type SebQuizServer struct {
	App  *fiber.App
	Game *game.Game
	Auth *auth.Auth
}

func logger() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		// Run the error handler now so the logged status reflects the real response.
		if err != nil {
			if handlerErr := c.App().ErrorHandler(c, err); handlerErr != nil {
				_ = c.SendStatus(fiber.StatusInternalServerError)
			}
		}
		log.LoggingMiddleware(log.RequestInfo{
			Method:  c.Method(),
			Path:    c.OriginalURL(),
			Status:  c.Response().StatusCode(),
			IP:      c.IP(),
			Latency: time.Since(start),
		})
		return nil
	}
}

func New(app *fiber.App, a *auth.Auth, g *game.Game) SebQuizServer {
	server := SebQuizServer{
		App:  app,
		Game: g,
		Auth: a,
	}

	// Set up the app
	app.Use(logger())
	app.Get("/status", server.StatusEndpoint)

	// api routes
	apiGroup := app.Group("/api")
	apiGroup.Post("/login", limiter.New(limiter.Config{
		Max:        5,
		Expiration: time.Minute,
	}), server.Login)

	// api/player routes
	playerGroup := apiGroup.Group("/player")
	playerGroup.Get("/token", server.GetGameToken)

	// api/admin routes
	adminGroup := apiGroup.Group("/admin", server.RequireAdmin)
	adminGroup.Get("/status", server.AdminStatusEndpoint)
	adminGroup.Post("/refresh", server.RefreshToken)
	adminGroup.Post("/start", server.StartGame)
	adminGroup.Post("/next", server.NextQuestion)
	adminGroup.Post("/reset", server.ResetGame)
	adminGroup.Get("/state", server.GetResponseState)

	gameGroup := apiGroup.Group("/game", server.RequirePlayer)
	gameGroup.Get("/state", server.GetGameState)
	gameGroup.Post("/answer", server.PostAnswer)

	app.Get("/*", static.New("./public"))

	return server
}
