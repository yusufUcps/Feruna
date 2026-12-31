package service

func (s *BeastServiceImpl) DeleteBeast(accountID uint, beastID uint) error {
	if _, err := s.getOwnedBeast(accountID, beastID); err != nil {
		return err
	}

	return s.BeastRepository.DeleteBeast(beastID)
}
