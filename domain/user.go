package domain

type User struct {
	ID       string `gorm:"type:varchar(100);primaryKey;column:user_id"`
	Username string `gorm:"column:username;not null"`
	TeamName string `gorm:"column:team_name;not null;index"` // ссылка на teams.team_name
	IsActive bool   `gorm:"column:is_active;not null;default:true"`
}

func (User) TableName() string {
	return "users"
}
