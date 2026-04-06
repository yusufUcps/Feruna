package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *TechniqueServiceImpl) CreateTechnique(accountID uint, request *web.CreateTechniqueRequest) (*domain.Technique, error) {
	user, err := s.getUserByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	techniqueDex, err := s.TechniqueRepository.GetTechniqueDexByID(request.TechniqueDexID)
	if err != nil {
		return nil, err
	}

	technique := &domain.Technique{
		UserID:         user.ID,
		TechniqueDexID: techniqueDex.ID,
		Name:           techniqueDex.Name,
		Description:    techniqueDex.Description,
		Rank:           techniqueDex.Rank,
		Type:           techniqueDex.Type,
		ItemTypes:      techniqueDex.ItemTypes,
		Level:          1,
		Experience:     0,
	}

	if err := s.TechniqueRepository.CreateTechnique(technique); err != nil {
		return nil, err
	}

	return s.TechniqueRepository.GetTechniqueByID(technique.ID)
}
