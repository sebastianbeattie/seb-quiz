package main

import (
	"sebtitle/api"
	"sebtitle/auth"
	"sebtitle/config"
	"sebtitle/game"

	"github.com/ElementalMP4/loggerino/log"
	"github.com/gofiber/fiber/v3"
)

func main() {
	secretsFile, _ := config.GetConfig(config.AdminSecretsFile)
	a, created, err := auth.Load(secretsFile)
	if err != nil {
		log.Fatalf("auth", "Failed to load admin secrets: %v", err)
	}
	if created {
		log.Okf("auth", "Created new admin TOTP secret in %s", secretsFile)
		log.Infof("auth", "Add this URL to your authenticator app: %s", a.OTPAuthURL())
	}

	quizFile, _ := config.GetConfig(config.QuizFile)
	quiz, err := game.LoadQuiz(quizFile)
	if err != nil {
		log.Fatalf("game", "Failed to load quiz: %v", err)
	}
	log.Okf("game", "Loaded quiz %q with %d questions from %s", quiz.Name, len(quiz.Questions), quizFile)

	app := fiber.New()
	s := api.New(app, a, game.New(quiz))

	bind, _ := config.GetConfig(config.ServerBind)

	log.Okf("server", "Listening on %s", bind)
	if err := s.App.Listen(bind, fiber.ListenConfig{EnablePrefork: false, DisableStartupMessage: true}); err != nil {
		log.Fatalf("server", "%v", err)
	}
}
