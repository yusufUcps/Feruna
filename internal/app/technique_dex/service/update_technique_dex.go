package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *TechniqueDexServiceImpl) UpdateTechniqueDex(techniqueDexID uint, request *web.UpdateTechniqueDexRequest) (*domain.TechniqueDex, error) {
	existingTechniqueDex, err := s.TechniqueDexRepository.GetTechniqueDexByID(techniqueDexID)
	if err != nil {
		return nil, err
	}

	if request.Name != nil {
		existingTechniqueDex.Name = *request.Name
	}
	if request.Description != nil {
		existingTechniqueDex.Description = *request.Description
	}
	if request.Rank != nil {
		existingTechniqueDex.Rank = *request.Rank
	}
	if request.Type != nil {
		existingTechniqueDex.Type = *request.Type
	}
	if request.ItemTypes != nil {
		existingTechniqueDex.ItemTypes = normalizeTechniqueItemTypes(*request.ItemTypes)
	}

	if err := s.TechniqueDexRepository.UpdateTechniqueDex(&domain.TechniqueDex{
		ID:          existingTechniqueDex.ID,
		Name:        existingTechniqueDex.Name,
		Description: existingTechniqueDex.Description,
		Rank:        existingTechniqueDex.Rank,
		Type:        existingTechniqueDex.Type,
		ItemTypes:   existingTechniqueDex.ItemTypes,
	}, request.AttributeIDs); err != nil {
		return nil, err
	}

	return s.TechniqueDexRepository.GetTechniqueDexByID(techniqueDexID)
}
