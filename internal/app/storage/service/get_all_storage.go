package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *StorageServiceImpl) GetAllStorage() ([]domain.Storage, error) {
	return s.StorageRepository.GetAllStorage()
}
