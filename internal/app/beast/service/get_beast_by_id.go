package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *BeastServiceImpl) GetBeastByID(accountID uint, beastID uint) (*domain.Beast, error) {
	return s.getOwnedBeast(accountID, beastID)
}
