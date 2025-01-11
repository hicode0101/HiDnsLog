package models

import "time"

type SysUser struct {
	UserId   int64  `json:"UserId" gorm:"column:UserId;primarykey;autoIncrement;unique;comment:用户ID"`
	UserName string `json:"UserName" gorm:"column:UserName;index;unique;comment:用户名;not null"`
	NickName string `json:"NickName" gorm:"column:NickName;not null"`
	PassWord string `json:"-" gorm:"column:PassWord;not null"`
	// 0:禁用,1:启用
	Status     int       `json:"Status" gorm:"column:Status;default:1"`
	SuperUser  bool      `json:"SuperUser" gorm:"column:SuperUser;default:false"`
	CreateTime time.Time `json:"CreateTime" gorm:"column:CreateTime"`
	LastUpdate time.Time `json:"LastUpdate" gorm:"column:LastUpdate"`
}

func (SysUser) TableName() string {
	return "t_sys_user"
}
