package service

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

const techniqueExperiencePerLevel = 100

func (s *TechniqueServiceImpl) getUserByAccountID(accountID uint) (*domain.User, error) {
	return s.UserRepository.GetUserByAccountID(accountID)
}

func (s *TechniqueServiceImpl) getOwnedTechnique(accountID uint, techniqueID uint) (*domain.Technique, error) {
	user, err := s.getUserByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	technique, err := s.TechniqueRepository.GetTechniqueByID(techniqueID)
	if err != nil {
		return nil, err
	}

	if technique.UserID != user.ID {
		return nil, fmt.Errorf("technique does not belong to user")
	}

	return technique, nil
}

func calculateTechniqueLevelFromExperience(experience int) int {
	return (experience / techniqueExperiencePerLevel) + 1
}

func applyTechniqueUpdates(technique *domain.Technique, request *web.UpdateTechniqueRequest) {
	if request.Name != nil {
		technique.Name = *request.Name
	}
	if request.Description != nil {
		technique.Description = *request.Description
	}
	if request.Rank != nil {
		technique.Rank = *request.Rank
	}
	if request.Type != nil {
		technique.Type = *request.Type
	}
	if request.ItemTypes != nil {
		technique.ItemTypes = *request.ItemTypes
	}
}
