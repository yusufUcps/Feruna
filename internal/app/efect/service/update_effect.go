package service

import (
	"fmt"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *EffectServiceImpl) UpdateEffect(effectID uint, request *web.UpdateEffectRequest) (*domain.Effect, error) {
	existingEffect, err := s.EffectRepository.GetEffectByID(effectID)
	if err != nil {
		return nil, err
	}

	if request.SkillDexID != nil {
		existingEffect.SkillDexID = *request.SkillDexID
	}
	if request.Name != nil {
		existingEffect.Name = *request.Name
	}
	if request.Description != nil {
		existingEffect.Description = *request.Description
	}
	if request.Type != nil {
		existingEffect.Type = *request.Type
	}
	if request.Stat != nil {
		existingEffect.Stat = *request.Stat
	}
	if request.Change != nil {
		existingEffect.Change = *request.Change
	}
	if request.Prob != nil {
		existingEffect.Prob = *request.Prob
	}
	if request.Time != nil {
		existingEffect.Time = *request.Time
	}

	lineMap := make(map[uint]domain.EffectLine, len(existingEffect.EffectLines))
	for _, existingLine := range existingEffect.EffectLines {
		lineMap[existingLine.ID] = existingLine
	}

	lines := make([]domain.EffectLine, 0)
	updateLines := request.EffectLines != nil
	if request.EffectLines != nil {
		lines = make([]domain.EffectLine, 0, len(*request.EffectLines))
		for _, lineRequest := range *request.EffectLines {
			if lineRequest.ID == nil {
				if lineRequest.Condition == nil || lineRequest.Line == nil {
					return nil, fmt.Errorf("condition and line are required for new effect line")
				}

				lines = append(lines, domain.EffectLine{
					Condition: *lineRequest.Condition,
					Line:      *lineRequest.Line,
				})
				continue
			}

			existingLine, ok := lineMap[*lineRequest.ID]
			if !ok {
				return nil, fmt.Errorf("effect line not found")
			}

			if lineRequest.Condition != nil {
				existingLine.Condition = *lineRequest.Condition
			}
			if lineRequest.Line != nil {
				existingLine.Line = *lineRequest.Line
			}

			lines = append(lines, domain.EffectLine{
				ID:        existingLine.ID,
				EffectID:  existingEffect.ID,
				Condition: existingLine.Condition,
				Line:      existingLine.Line,
			})
		}
	}

	if err := s.EffectRepository.UpdateEffectWithLines(&domain.Effect{
		ID:          existingEffect.ID,
		SkillDexID:  existingEffect.SkillDexID,
		Name:        existingEffect.Name,
		Description: existingEffect.Description,
		Type:        existingEffect.Type,
		Stat:        existingEffect.Stat,
		Change:      existingEffect.Change,
		Prob:        existingEffect.Prob,
		Time:        existingEffect.Time,
	}, lines, updateLines); err != nil {
		return nil, err
	}

	return s.EffectRepository.GetEffectByID(existingEffect.ID)
}
