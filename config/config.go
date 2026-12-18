package config

import "os"

const ServerBind string = "SERVER_BIND"
const AdminSecretsFile string = "ADMIN_SECRETS_FILE"
const QuizFile string = "QUIZ_FILE"

var config map[string]string = map[string]string{
	ServerBind:       ":3000",
	AdminSecretsFile: "data/admin_secrets.json",
	QuizFile:         "data/quiz.json",
}

func init() {
	for k := range config {
		override, isOverriden := os.LookupEnv(k)
		if isOverriden {
			config[k] = override
		}
	}
}

func GetConfig(key string) (string, bool) {
	v, ok := config[key]
	return v, ok
}
