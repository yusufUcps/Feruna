package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *SkillDexServiceImpl) GetSkillDexByID(skillDexID uint) (*domain.SkillDex, error) {
	return s.SkillDexRepository.GetSkillDexByID(skillDexID)
}
