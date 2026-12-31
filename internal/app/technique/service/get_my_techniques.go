package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *TechniqueServiceImpl) GetMyTechniques(accountID uint) ([]domain.Technique, error) {
	user, err := s.getUserByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	return s.TechniqueRepository.GetTechniquesByUserID(user.ID)
}
