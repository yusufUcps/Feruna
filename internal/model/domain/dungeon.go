package domain

type Dungeon struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(150)" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Difficulty  string    `gorm:"type:varchar(50)" json:"difficulty"`

	EnergyCost  int       `json:"energy_cost"`
	MinLevel    int       `json:"min_level"`
	TimeLimit   int       `json:"time_limit"` // dalam detik

	Monsters    []MonsterDungeon `gorm:"foreignKey:DungeonID" json:"monsters,omitempty"`
	DropItems   []DropItem       `gorm:"foreignKey:DungeonID" json:"drop_items,omitempty"`
}