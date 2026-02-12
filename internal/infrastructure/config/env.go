package config

import (
	"log"
	"os"
	"sync"

	"github.com/joho/godotenv"
)

type Env struct {
	DynamoRegion string
	DynamoEndpoint string
}

var (
	instance *Env
	once sync.Once
)

func Get(filepath string) *Env {
	once.Do(func() {
		log.Println("ENV -> ", filepath)
		err := godotenv.Load(filepath)
		if err != nil {
			log.Println("failed to load env variables", err)
			panic(err)
		}

		instance = &Env{
			DynamoEndpoint: os.Getenv("DYNAMO_DB_ENDPOINT"),
			DynamoRegion: os.Getenv("DYNAMO_DB_REGION"),
		}
	})
	
	return instance
}