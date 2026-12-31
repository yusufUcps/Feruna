package domain

import (
	"encoding/json"
	"regexp"
	"strings"
)

type Attribute struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"type:varchar(100);not null;unique" json:"name"`
	Description string `gorm:"type:text" json:"description"`

	BeastDexes         []BeastDex     `gorm:"many2many:beast_dex_atts;" json:"beast_dex,omitempty"`
	WeaknessBeastDexes []BeastDex     `gorm:"many2many:beast_dex_weakness_atts;" json:"weakness_beast_dex,omitempty"`
	SkillDexes         []SkillDex     `gorm:"many2many:skill_dex_atts;" json:"skill_dex,omitempty"`
	TechniqueDexes     []TechniqueDex `gorm:"many2many:technique_dex_atts;" json:"technique_dex,omitempty"`
	ItemDexes          []ItemDex      `gorm:"many2many:items_atts;" json:"item_dex,omitempty"`
}

var attributeNameSuffixPattern = regexp.MustCompile(`\s+\d+$`)

func (a Attribute) MarshalJSON() ([]byte, error) {
	type attributeAlias Attribute

	return json.Marshal(struct {
		attributeAlias
		Name string `json:"name"`
	}{
		attributeAlias: attributeAlias(a),
		Name:           normalizeAttributeResponseName(a.Name),
	})
}

func normalizeAttributeResponseName(name string) string {
	cleaned := strings.TrimSpace(name)
	if cleaned == "" {
		return cleaned
	}

	return attributeNameSuffixPattern.ReplaceAllString(cleaned, "")
}
