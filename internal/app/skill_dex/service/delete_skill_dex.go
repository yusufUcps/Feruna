package service

func (s *SkillDexServiceImpl) DeleteSkillDex(skillDexID uint) error {
	if _, err := s.SkillDexRepository.GetSkillDexByID(skillDexID); err != nil {
		return err
	}

	return s.SkillDexRepository.DeleteSkillDex(skillDexID)
}
