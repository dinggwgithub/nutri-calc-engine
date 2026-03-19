package models

type NutrientAverage struct {
	ID           uint    `gorm:"primaryKey" json:"id"`
	Gender       string  `gorm:"column:gender" json:"gender"`
	Age          int     `gorm:"column:age" json:"age"`
	Crowd        string  `gorm:"column:crowd" json:"crowd"`
	Region       string  `gorm:"column:region" json:"region"`
	NutrientName string  `gorm:"column:nutrient_name" json:"nutrient_name"`
	Value        float64 `gorm:"column:value" json:"value"`
	Unit         string  `gorm:"column:unit" json:"unit"`
}

func (NutrientAverage) TableName() string {
	return "nutrient_average"
}
