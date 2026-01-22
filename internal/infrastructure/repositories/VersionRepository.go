package repositories

import (
	"log"

	"github.com/CaioDS/fli_scraping/internal/domain/models"
	"github.com/CaioDS/fli_scraping/internal/infrastructure/context"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
)

type VersionRepository struct {
	dbContext *context.DbContext
}

func NewVersionsRepository(dbContext *context.DbContext) *VersionRepository {
	return &VersionRepository{
		dbContext: dbContext,
	}
}

func (v *VersionRepository) GetVersions() (*[]models.Version, error) {

	result, err := v.dbContext.Get("sdk_versions")

	if err != nil || len(result) == 0 {
		log.Fatalln("Failed to retrieve available versions:", err)
		return nil, err
	}

	var parsedResults []models.Version
	attributevalue.UnmarshalListOfMaps(result, &parsedResults)

	return &parsedResults, nil
}