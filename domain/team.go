package domain

type Team struct {
	Name string `gorm:"column:team_name;primaryKey"`

	Members []User `gorm:"foreignKey:TeamName;references:Name"`
}

func (Team) TableName() string {
	return "teams"
}

type TeamMember struct {
	ID       string
	Username string
	IsActive bool
}
