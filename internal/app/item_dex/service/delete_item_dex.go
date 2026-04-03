package service

func (s *ItemDexServiceImpl) DeleteItemDex(itemDexID uint) error {
	if _, err := s.ItemDexRepository.GetItemDexByID(itemDexID); err != nil {
		return err
	}

	return s.ItemDexRepository.DeleteItemDex(itemDexID)
}
