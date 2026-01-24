package dto

import "github.com/CaioDS/fli_scraping/internal/domain/models"

type ExtractByVersionDto struct {
	OsSystem models.OsVersionType
	Versions *[]models.SdkVersion
}