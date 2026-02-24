package domain

type MonsterDrop struct {
	ID        uint `gorm:"primaryKey" json:"id"`

	MonsterID uint `json:"monster_id"`
	ItemDexID uint `json:"item_dex_id"`

	ProbDrop  int  `json:"prob_drop"` // persen (0-100)
	DropLine  int  `json:"drop_line"` // group drop table

	Monster   MonsterDungeon `gorm:"foreignKey:MonsterID" json:"-"`
	ItemDex   ItemDex        `gorm:"foreignKey:ItemDexID" json:"item_dex,omitempty"`
}