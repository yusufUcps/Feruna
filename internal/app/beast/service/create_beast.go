package service

import (
	"fmt"

	skillservice "github.com/yusufUcps/Feruna/internal/app/skill/service"
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *BeastServiceImpl) CreateBeast(accountID uint, request *web.CreateBeastRequest) (*domain.Beast, error) {
	user, err := s.getUserByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	beastDex, err := s.BeastRepository.GetBeastDexByID(request.BeastDexID)
	if err != nil {
		return nil, err
	}

	skillDexes, err := s.SkillRepository.GetSkillDexesByBeastDexID(request.BeastDexID)
	if err != nil {
		return nil, err
	}

	if len(request.SkillDexIDs) > 0 {
		allowed := make(map[uint]domain.SkillDex, len(skillDexes))
		for _, skillDex := range skillDexes {
			allowed[skillDex.ID] = skillDex
		}

		selected := make([]domain.SkillDex, 0, len(request.SkillDexIDs))
		seen := make(map[uint]struct{}, len(request.SkillDexIDs))
		for _, skillDexID := range request.SkillDexIDs {
			if _, ok := seen[skillDexID]; ok {
				continue
			}
			seen[skillDexID] = struct{}{}

			skillDex, ok := allowed[skillDexID]
			if !ok {
				return nil, fmt.Errorf("one or more skill dex not found or not linked to beast dex")
			}

			selected = append(selected, skillDex)
		}

		skillDexes = selected
	}

	beast := &domain.Beast{
		UserID:      user.ID,
		BeastDexID:  beastDex.ID,
		Name:        beastDex.Name,
		Image:       beastDex.Image,
		Species:     beastDex.Species,
		Rarity:      beastDex.Rarity,
		Quality:     beastDex.Quality,
		Description: beastDex.Description,
		Level:       1,
		Experience:  0,
		HP:          beastDex.BaseHP,
		Energy:      beastDex.BaseEnergy,
		Power:       beastDex.BasePower,
		Resistance:  beastDex.BaseResistance,
		Speed:       beastDex.BaseSpeed,
		Defense:     beastDex.BaseDefense,
	}

	if err := s.BeastRepository.CreateBeastWithSkills(beast, skillservice.BuildOwnedSkills(skillDexes)); err != nil {
		return nil, err
	}

	return s.BeastRepository.GetBeastByID(beast.ID)
}
