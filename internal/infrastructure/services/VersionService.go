package services

import (
	"log"
	"sync"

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

func (s *VersionService) GetVersions() (*[]models.Version, error) {
	versions, err := s.versionRepository.GetVersions()
	if err != nil {
		log.Fatalln("Fail to retrieve versions")
		return nil, err
	}

	return versions, nil
}

func (s *VersionService) AddVersion(version models.Version) {
	err := s.versionRepository.AddVersion(version)
	if err != nil {
		log.Fatalln("Error adding version:", err)
	}
}

func (s *VersionService) AddVersionsBatch(batch []models.Version) {
	channels := make(chan error, len(batch))
	wg := sync.WaitGroup{}

	for i := 0; i < len(batch); i++ {
		wg.Add(1)

		go func(index int, channel chan error, wg *sync.WaitGroup) {
			defer wg.Done()
			err := s.versionRepository.AddVersion(batch[index])
			if err != nil {
				channel <- err
			}

		}(i, channels, &wg)
	}

	wg.Wait()
	close(channels)

	for err := range channels {
		if err != nil {
			log.Fatalln("Error adding version:", err)
		}
	}

}