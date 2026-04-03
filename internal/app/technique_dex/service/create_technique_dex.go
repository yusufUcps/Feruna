package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *TechniqueDexServiceImpl) CreateTechniqueDex(request *web.CreateTechniqueDexRequest) (*domain.TechniqueDex, error) {
	techniqueDex := &domain.TechniqueDex{
		Name:        request.Name,
		Description: request.Description,
		Rank:        request.Rank,
		Type:        request.Type,
		ItemTypes:   normalizeTechniqueItemTypes(request.ItemTypes),
	}

	if err := s.TechniqueDexRepository.CreateTechniqueDex(techniqueDex, request.AttributeIDs); err != nil {
		return nil, err
	}

	return s.TechniqueDexRepository.GetTechniqueDexByID(techniqueDex.ID)
}
