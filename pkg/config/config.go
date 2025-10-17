package config

import (
	"log"
	"os"
)

type Config struct {
	JWTKey       []byte
	TodoPassword string
}

var AppConfig Config

func Load() {
	AppConfig = Config{
		JWTKey:       []byte(os.Getenv("JWT_KEY")),
		TodoPassword: os.Getenv("TODO_PASSWORD"),
	}

	if len(AppConfig.JWTKey) == 0 {
		log.Println("JWT_KEY не задан, используется дефолтное значение")
		AppConfig.JWTKey = []byte("default_insecure_key")
	}

	if AppConfig.TodoPassword == "" {
		log.Println("TODO_PASSWORD не задан")
	}
}
