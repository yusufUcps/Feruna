package domain

type MonsterDungeon struct {
	ID         uint `gorm:"primaryKey" json:"id"`

	DungeonID  uint `json:"dungeon_id"`
	BeastDexID uint `json:"beast_dex_id"`

	Level      int  `json:"level"`
	ExpDrop    int  `json:"exp_drop"`

	Dungeon    Dungeon  `gorm:"foreignKey:DungeonID" json:"-"`
	BeastDex   BeastDex `gorm:"foreignKey:BeastDexID" json:"beast_dex,omitempty"`

	Drops      []MonsterDrop `gorm:"foreignKey:MonsterID" json:"drops,omitempty"`
}