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

type BatchQueryItem struct {
	Gender       string `json:"gender" binding:"required"`
	Age          int    `json:"age" binding:"required"`
	Crowd        string `json:"crowd" binding:"required"`
	NutrientName string `json:"nutrient_name,omitempty"`
}

type BatchQueryRequest struct {
	Items []BatchQueryItem `json:"items" binding:"required,dive"`
}

type BatchQueryResultItem struct {
	Gender       string             `json:"gender"`
	Age          int                `json:"age"`
	Crowd        string             `json:"crowd"`
	NutrientName string             `json:"nutrient_name,omitempty"`
	Data         map[string][]NutrientAverage `json:"data"`
}

type BatchQueryResponse struct {
	Code    int                  `json:"code"`
	Message string               `json:"message"`
	Data    []BatchQueryResultItem `json:"data"`
}
