package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *TechniqueServiceImpl) UpdateTechnique(accountID uint, techniqueID uint, request *web.UpdateTechniqueRequest) (*domain.Technique, error) {
	technique, err := s.getOwnedTechnique(accountID, techniqueID)
	if err != nil {
		return nil, err
	}

	if request.TechniqueDexID != nil {
		techniqueDex, err := s.TechniqueRepository.GetTechniqueDexByID(*request.TechniqueDexID)
		if err != nil {
			return nil, err
		}

		technique.TechniqueDexID = techniqueDex.ID
		technique.Name = techniqueDex.Name
		technique.Description = techniqueDex.Description
		technique.Rank = techniqueDex.Rank
		technique.Type = techniqueDex.Type
		technique.ItemTypes = techniqueDex.ItemTypes
	}

	applyTechniqueUpdates(technique, request)

	if err := s.TechniqueRepository.UpdateTechnique(technique); err != nil {
		return nil, err
	}

	return s.TechniqueRepository.GetTechniqueByID(techniqueID)
}
