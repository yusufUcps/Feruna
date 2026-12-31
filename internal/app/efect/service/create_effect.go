package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *EffectServiceImpl) CreateEffect(request *web.CreateEffectRequest) (*domain.Effect, error) {
	effect := &domain.Effect{
		SkillDexID:  request.SkillDexID,
		Name:        request.Name,
		Description: request.Description,
		Type:        request.Type,
		Stat:        request.Stat,
		Change:      request.Change,
		Prob:        request.Prob,
		Time:        request.Time,
	}

	lines := make([]domain.EffectLine, 0, len(request.EffectLines))
	for _, line := range request.EffectLines {
		lines = append(lines, domain.EffectLine{
			Condition: line.Condition,
			Line:      line.Line,
		})
	}

	if err := s.EffectRepository.CreateEffectWithLines(effect, lines); err != nil {
		return nil, err
	}

	return s.EffectRepository.GetEffectByID(effect.ID)
}
