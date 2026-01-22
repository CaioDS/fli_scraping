package services

import (
	"github.com/CaioDS/fli_scraping/internal/domain/models"
	"github.com/CaioDS/fli_scraping/internal/infrastructure/repositories"
)

type VersionService struct {
	versionRepository *repositories.VersionRepository
}

func NewVersionService(versionRepostory *repositories.VersionRepository) *VersionService {
	return &VersionService{
		versionRepository: versionRepostory,
	}
}

func (s *VersionService) AddVersionsBatch(batch []models.SdkVersion) {
	
}