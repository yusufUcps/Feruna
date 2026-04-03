package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func mapCreateItemEffects(requests []web.CreateItemEffectRequest) []domain.ItemEffect {
	effects := make([]domain.ItemEffect, 0, len(requests))
	for _, effect := range requests {
		effects = append(effects, domain.ItemEffect{
			Stat:       effect.Stat,
			Bonus:      effect.Bonus,
			SkillDexID: effect.SkillDexID,
			SkillProb:  effect.SkillProb,
		})
	}

	return effects
}
