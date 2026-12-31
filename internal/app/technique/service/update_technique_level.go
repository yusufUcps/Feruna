package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *TechniqueServiceImpl) UpdateTechniqueLevel(accountID uint, techniqueID uint, request *web.UpdateTechniqueLevelRequest) (*domain.Technique, error) {
	technique, err := s.getOwnedTechnique(accountID, techniqueID)
	if err != nil {
		return nil, err
	}

	if err := s.TechniqueRepository.UpdateTechniqueLevel(technique.ID, request.Level); err != nil {
		return nil, err
	}

	return s.TechniqueRepository.GetTechniqueByID(techniqueID)
}
