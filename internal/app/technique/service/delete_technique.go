package service

func (s *TechniqueServiceImpl) DeleteTechnique(accountID uint, techniqueID uint) error {
	if _, err := s.getOwnedTechnique(accountID, techniqueID); err != nil {
		return err
	}

	return s.TechniqueRepository.DeleteTechnique(techniqueID)
}
