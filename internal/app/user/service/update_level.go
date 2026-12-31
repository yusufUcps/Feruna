package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *UserServiceImpl) UpdateLevel(userID uint, request *web.UpdateLevelRequest) (*domain.User, error) {
	if _, err := s.UserRepository.GetUserByID(userID); err != nil {
		return nil, err
	}

	if err := s.UserRepository.UpdateLevel(userID, request.Level); err != nil {
		return nil, err
	}

	return s.UserRepository.GetUserByID(userID)
}
