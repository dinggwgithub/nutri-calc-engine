package models

// NutrientAverage 营养素平均值模型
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

// BatchQueryItem 批量查询单项请求
type BatchQueryItem struct {
	Gender string `json:"gender" binding:"required" example:"男"`
	Age    int    `json:"age" binding:"required" example:"30"`
	Crowd  string `json:"crowd" binding:"required" example:"成年人"`
}

// BatchQueryRequest 批量查询请求
type BatchQueryRequest struct {
	Items        []BatchQueryItem `json:"items" binding:"required,min=1"`
	NutrientName string           `json:"nutrient_name,omitempty" example:"蛋白质"`
}

// BatchQueryResult 批量查询单项结果
type BatchQueryResult struct {
	Gender string                       `json:"gender" example:"男"`
	Age    int                          `json:"age" example:"30"`
	Crowd  string                       `json:"crowd" example:"成年人"`
	Data   map[string][]NutrientAverage `json:"data"`
}

// BatchQueryResponse 批量查询响应
type BatchQueryResponse struct {
	Code    int                `json:"code" example:"200"`
	Message string             `json:"message" example:"success"`
	Data    []BatchQueryResult `json:"data"`
}
