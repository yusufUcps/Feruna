package service

func (s *StorageServiceImpl) DeleteStorage(storageID uint) error {
	if _, err := s.StorageRepository.GetStorageByID(storageID); err != nil {
		return err
	}

	return s.StorageRepository.DeleteStorage(storageID)
}
