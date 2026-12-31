package service

import (
	"fmt"
	"strings"

	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

type attributeResolver struct {
	service       *BeastDexServiceImpl
	byName        map[string]*domain.Attribute
	byDescription map[string]*domain.Attribute
}

func (s *BeastDexServiceImpl) newAttributeResolver() (*attributeResolver, error) {
	attributes, err := s.AttributeRepository.GetAllAttribute()
	if err != nil {
		return nil, err
	}

	resolver := &attributeResolver{
		service:       s,
		byName:        make(map[string]*domain.Attribute, len(attributes)),
		byDescription: make(map[string]*domain.Attribute, len(attributes)),
	}

	for i := range attributes {
		resolver.register(&attributes[i])
	}

	return resolver, nil
}

func (r *attributeResolver) ResolveIDs(attributes []domain.Attribute) ([]uint, error) {
	attributeIDs := make([]uint, 0, len(attributes))
	seen := make(map[uint]struct{}, len(attributes))

	for _, attr := range attributes {
		resolved, err := r.ResolveAttribute(attr)
		if err != nil {
			return nil, err
		}
		if resolved == nil {
			continue
		}
		if _, exists := seen[resolved.ID]; exists {
			continue
		}
		seen[resolved.ID] = struct{}{}
		attributeIDs = append(attributeIDs, resolved.ID)
	}

	return attributeIDs, nil
}

func (r *attributeResolver) ResolveRequestAttribute(request web.CreateBeastDexAttributeRequest) (*domain.Attribute, error) {
	return r.ResolveAttribute(domain.Attribute{
		Name:        request.Name,
		Description: request.Description,
	})
}

func (r *attributeResolver) ResolveAttribute(attribute domain.Attribute) (*domain.Attribute, error) {
	name := strings.TrimSpace(attribute.Name)
	description := strings.TrimSpace(attribute.Description)
	descriptionKey := normalizeAttributeDescription(description)

	if descriptionKey != "" {
		if existing, ok := r.byDescription[descriptionKey]; ok {
			return existing, nil
		}
	}

	nameKey := normalizeAttributeKey(name)
	if nameKey == "" {
		if descriptionKey == "" {
			return nil, nil
		}
		name = "attribute"
		nameKey = normalizeAttributeKey(name)
	}

	if existing, ok := r.byName[nameKey]; ok {
		if normalizeAttributeDescription(existing.Description) == descriptionKey {
			return existing, nil
		}
		name = r.nextUniqueName(name)
	}

	created := &domain.Attribute{
		Name:        name,
		Description: description,
	}

	if err := r.service.AttributeRepository.CreateAttribute(created); err != nil {
		return nil, err
	}

	r.register(created)
	return created, nil
}

func (r *attributeResolver) nextUniqueName(base string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		base = "attribute"
	}

	if _, exists := r.byName[normalizeAttributeKey(base)]; !exists {
		return base
	}

	for suffix := 2; ; suffix++ {
		candidate := fmt.Sprintf("%s %d", base, suffix)
		if _, exists := r.byName[normalizeAttributeKey(candidate)]; !exists {
			return candidate
		}
	}
}

func (r *attributeResolver) register(attribute *domain.Attribute) {
	if attribute == nil {
		return
	}

	nameKey := normalizeAttributeKey(attribute.Name)
	if nameKey != "" {
		r.byName[nameKey] = attribute
	}

	descriptionKey := normalizeAttributeDescription(attribute.Description)
	if descriptionKey != "" {
		r.byDescription[descriptionKey] = attribute
	}
}

func normalizeAttributeDescription(description string) string {
	parts := strings.Fields(strings.ToLower(strings.TrimSpace(description)))
	return strings.Join(parts, " ")
}
