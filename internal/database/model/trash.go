package model

type ClientTrash struct {
	ID       int64 `gorm:"primaryKey"`
	Email    string
	Until    int64  `gorm:"index"`
	Snapshot string `json:"-" gorm:"type:text"`
}
