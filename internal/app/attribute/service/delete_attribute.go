package service

func (s *AttributeServiceImpl) DeleteAttribute(attributeID uint) error {
	if _, err := s.AttributeRepository.GetAttributeByID(attributeID); err != nil {
		return err
	}

	return s.AttributeRepository.DeleteAttribute(attributeID)
}
