package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *BeastServiceImpl) GetMyBeasts(accountID uint) ([]domain.Beast, error) {
	user, err := s.getUserByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	return s.BeastRepository.GetBeastsByUserID(user.ID)
}
