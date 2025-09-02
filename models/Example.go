package models

type Example struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	Sid        uint   `json:"sid"`
	Content    string `json:"content"`
	Createtime int64  `json:"createtime"`
}

func (Example) TableName() string {
	return "ex_example"
}
