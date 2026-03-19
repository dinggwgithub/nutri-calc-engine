package models

// BatchQueryItem 批量查询项
type BatchQueryItem struct {
	Gender string `json:"gender" binding:"required"`
	Age    int    `json:"age" binding:"required"`
	Crowd  string `json:"crowd" binding:"required"`
}

// BatchQueryRequest 批量查询请求
type BatchQueryRequest struct {
	Items        []BatchQueryItem `json:"items" binding:"required,min=1,max=100"`
	NutrientName string           `json:"nutrient_name,omitempty"`
}

// BatchQueryResponseItem 批量查询响应项
type BatchQueryResponseItem struct {
	Request BatchQueryItem                 `json:"request"`
	Data    map[string][]NutrientAverage   `json:"data"`
	Error   string                         `json:"error,omitempty"`
}

// BatchQueryResponse 批量查询响应
type BatchQueryResponse struct {
	Code    int                      `json:"code"`
	Message string                   `json:"message"`
	Data    []BatchQueryResponseItem `json:"data"`
}
