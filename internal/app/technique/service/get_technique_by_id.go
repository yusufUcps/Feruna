package service

import "github.com/yusufUcps/Feruna/internal/model/domain"

func (s *TechniqueServiceImpl) GetTechniqueByID(accountID uint, techniqueID uint) (*domain.Technique, error) {
	return s.getOwnedTechnique(accountID, techniqueID)
}
