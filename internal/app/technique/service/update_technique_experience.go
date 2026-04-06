package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *TechniqueServiceImpl) UpdateTechniqueExperience(accountID uint, techniqueID uint, request *web.UpdateTechniqueExperienceRequest) (*domain.Technique, error) {
	technique, err := s.getOwnedTechnique(accountID, techniqueID)
	if err != nil {
		return nil, err
	}

	level := calculateTechniqueLevelFromExperience(request.Experience)
	if err := s.TechniqueRepository.UpdateTechniqueExperience(technique.ID, request.Experience, level); err != nil {
		return nil, err
	}

	return s.TechniqueRepository.GetTechniqueByID(techniqueID)
}
