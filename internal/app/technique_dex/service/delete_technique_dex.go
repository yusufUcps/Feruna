package service

func (s *TechniqueDexServiceImpl) DeleteTechniqueDex(techniqueDexID uint) error {
	if _, err := s.TechniqueDexRepository.GetTechniqueDexByID(techniqueDexID); err != nil {
		return err
	}

	return s.TechniqueDexRepository.DeleteTechniqueDex(techniqueDexID)
}
