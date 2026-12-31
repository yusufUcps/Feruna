package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *TechniqueDexServiceImpl) GetAllTechniqueDex() ([]domain.TechniqueDex, error) {
	return s.TechniqueDexRepository.GetAllTechniqueDex()
}
