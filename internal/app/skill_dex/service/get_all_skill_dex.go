package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *SkillDexServiceImpl) GetAllSkillDex() ([]domain.SkillDex, error) {
	return s.SkillDexRepository.GetAllSkillDex()
}
