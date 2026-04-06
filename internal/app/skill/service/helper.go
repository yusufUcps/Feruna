package service

import (
	"github.com/yusufUcps/Feruna/internal/model/domain"
	"github.com/yusufUcps/Feruna/internal/model/web"
)

const experiencePerLevel = 100

func BuildOwnedSkills(skillDexes []domain.SkillDex) []domain.Skill {
	skills := make([]domain.Skill, 0, len(skillDexes))

	for _, skillDex := range skillDexes {
		skills = append(skills, domain.Skill{
			SkillDexID:  skillDex.ID,
			Name:        skillDex.Name,
			Description: skillDex.Description,
			Type:        skillDex.Type,
			Cost:        skillDex.Cost,
			Power:       skillDex.Power,
			Experience:  0,
			Level:       1,
		})
	}

	return skills
}

func CalculateLevelFromExperience(experience int) int {
	return (experience / experiencePerLevel) + 1
}

func ApplyOwnedSkillUpdates(skill *domain.Skill, request *web.UpdateOwnedSkillRequest) {
	if request.Name != nil {
		skill.Name = *request.Name
	}
	if request.Description != nil {
		skill.Description = *request.Description
	}
	if request.Type != nil {
		skill.Type = *request.Type
	}
	if request.Cost != nil {
		skill.Cost = *request.Cost
	}
	if request.Power != nil {
		skill.Power = *request.Power
	}
	if request.Experience != nil {
		skill.Experience = *request.Experience
	}
	if request.Level != nil {
		skill.Level = *request.Level
	}
}
