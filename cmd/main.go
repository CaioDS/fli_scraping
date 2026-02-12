package main

import (
	"flag"
	"fmt"
	"slices"

	"github.com/CaioDS/fli_scraping/internal/domain/models"
	"github.com/CaioDS/fli_scraping/internal/infrastructure/config"
	"github.com/CaioDS/fli_scraping/internal/infrastructure/context"
	"github.com/CaioDS/fli_scraping/internal/infrastructure/repositories"

	"github.com/CaioDS/fli_scraping/internal/infrastructure/services"
)

func main() {
	fmt.Println("Starting FLI Scraping Service")
	
	// ENV SETUP
	envPath := flag.String("config", ".env", "Path to the .env file")
	flag.Parse()
	env := config.Get(*envPath)
	
	// DB CONTEXT
	dbContext, err := context.NewDbContext(env.DynamoEndpoint, env.DynamoRegion)
 	if err != nil {
		panic("Failed to stablish a connection with the database")
	}

	// REPOSITORIES
	versionRepository := repositories.NewVersionsRepository(dbContext)
	
	// SERVICES
	versionService := services.NewVersionService(versionRepository)
	scrapingService := services.NewPlaywrightScrapingService()
	versions, err := scrapingService.Run()
	if err != nil {
		panic(err)
	}

	existingVersions, err := versionService.GetVersions()
	if err != nil {
		panic(err)
	}

	for _, element := range *versions {
		alreadyCreated := slices.IndexFunc(*existingVersions, func (i models.Version) bool { return i.Version == element.Version })
		if alreadyCreated == -1 {
			versionService.AddVersion(element)
			fmt.Println(element.Version, element.Darwin_arm64, element.Darwin_intel, element.Linux_x64, element.Windows)
		}
	}

	fmt.Println("Finishing FLI Scraping Service")
}