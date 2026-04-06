package service

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

const experiencePerLevel = 100

func (s *BeastServiceImpl) getUserByAccountID(accountID uint) (*domain.User, error) {
	return s.UserRepository.GetUserByAccountID(accountID)
}

func (s *BeastServiceImpl) getOwnedBeast(accountID uint, beastID uint) (*domain.Beast, error) {
	user, err := s.getUserByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	beast, err := s.BeastRepository.GetBeastByID(beastID)
	if err != nil {
		return nil, err
	}

	if beast.UserID != user.ID {
		return nil, fmt.Errorf("beast does not belong to user")
	}

	return beast, nil
}

func calculateLevelFromExperience(experience int) int {
	return (experience / experiencePerLevel) + 1
}

func applyBeastUpdates(beast *domain.Beast, request *web.UpdateBeastRequest) {
	if request.Name != nil {
		beast.Name = *request.Name
	}
	if request.Image != nil {
		beast.Image = *request.Image
	}
	if request.Species != nil {
		beast.Species = *request.Species
	}
	if request.Rarity != nil {
		beast.Rarity = *request.Rarity
	}
	if request.Quality != nil {
		beast.Quality = *request.Quality
	}
	if request.Description != nil {
		beast.Description = *request.Description
	}
	if request.Level != nil {
		beast.Level = *request.Level
	}
	if request.Experience != nil {
		beast.Experience = *request.Experience
	}
	if request.HP != nil {
		beast.HP = *request.HP
	}
	if request.Energy != nil {
		beast.Energy = *request.Energy
	}
	if request.Power != nil {
		beast.Power = *request.Power
	}
	if request.Resistance != nil {
		beast.Resistance = *request.Resistance
	}
	if request.Speed != nil {
		beast.Speed = *request.Speed
	}
	if request.Defense != nil {
		beast.Defense = *request.Defense
	}
}
