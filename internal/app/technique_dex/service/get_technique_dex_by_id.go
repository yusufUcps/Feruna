package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *TechniqueDexServiceImpl) GetTechniqueDexByID(techniqueDexID uint) (*domain.TechniqueDex, error) {
	return s.TechniqueDexRepository.GetTechniqueDexByID(techniqueDexID)
}
