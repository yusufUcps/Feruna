package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *UserServiceImpl) UpdateExperience(userID uint, request *web.UpdateExperienceRequest) (*domain.User, error) {
	if _, err := s.UserRepository.GetUserByID(userID); err != nil {
		return nil, err
	}

	if err := s.UserRepository.UpdateExperience(userID, request.Experience); err != nil {
		return nil, err
	}

	return s.UserRepository.GetUserByID(userID)
}
