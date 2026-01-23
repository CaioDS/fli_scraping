package main

import (
	"fmt"

	// "github.com/CaioDS/fli_scraping/internal/infrastructure/config"
	// "github.com/CaioDS/fli_scraping/internal/infrastructure/context"
	// "github.com/CaioDS/fli_scraping/internal/infrastructure/repositories"
	"github.com/CaioDS/fli_scraping/internal/domain/models"
	"github.com/CaioDS/fli_scraping/internal/infrastructure/services"
)

func main() {
	fmt.Println("Starting FLI Scraping Service")
	
	// ENV SETUP
	// env := config.Get()
	
	// DB CONTEXT
	// dbContext, err := context.NewDbContext(env.DynamoEndpoint, env.DynamoRegion)
 	// if err != nil {
	// 	panic("Failed to stablish a connection with the database")
	// }

	// REPOSITORIES
	// versionRepository := repositories.NewVersionsRepository(dbContext)
	
	// SERVICES
	// versionService := services.NewVersionService(versionRepository)
	scrapingService := services.NewPlaywrightScrapingService()
	versions, err := scrapingService.Run(models.Windows)
	if err != nil {
		panic(err)
	}

	// versionService.AddVersionsBatch(*versions)

	for _, element := range *versions {
		fmt.Println(element.Url, element.Version)
	}
}