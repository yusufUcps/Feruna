package service

import (
	"context"

	"github.com/yusufUcps/Feruna/internal/model/web"
)

func (s *TechniqueDexServiceImpl) GenerateTechniqueAndCreate(ctx context.Context, request *web.GenerateTechniqueRequest) (*web.GenerateTechniqueResponse, error) {
	generated, err := s.OpenAI.GenerateTechnique(ctx, *request)
	if err != nil {
		return nil, err
	}

	resolver, err := s.newAttributeResolver()
	if err != nil {
		return nil, err
	}

	attributeIDs, err := resolver.ResolveIDs(generated.TechniqueDex.Attributes)
	if err != nil {
		return nil, err
	}

	createRequest := &web.CreateTechniqueDexRequest{
		Name:         generated.TechniqueDex.Name,
		Description:  generated.Description,
		Rank:         generated.TechniqueDex.Rank,
		Type:         generated.TechniqueDex.Type,
		ItemTypes:    generated.TechniqueDex.ItemTypes,
		AttributeIDs: attributeIDs,
	}

	created, err := s.CreateTechniqueDex(createRequest)
	if err != nil {
		return nil, err
	}

	generated.TechniqueDex = *created
	generated.Description = created.Description
	return generated, nil
}
