package controllers

import (
	"net/http"
	"nutrition-goal-system/config"
	"nutrition-goal-system/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetNutrientAverage 获取营养素平均值
// @Summary 获取营养素平均值
// @Description 根据性别、年龄、人群获取全国/城市/农村等各地区的营养素平均值
// @Tags 营养数据
// @Accept json
// @Produce json
// @Param gender query string true "性别"
// @Param age query int true "年龄"
// @Param crowd query string true "人群"
// @Param nutrient_name query string false "营养素名称（可选）"
// @Success 200 {object} map[string]interface{} "成功返回"
// @Failure 400 {object} map[string]string "参数错误"
// @Failure 500 {object} map[string]string "服务器错误"
// @Router /nutrient/average [get]
func GetNutrientAverage(c *gin.Context) {
	gender := c.Query("gender")
	ageStr := c.Query("age")
	crowd := c.Query("crowd")
	nutrientName := c.Query("nutrient_name")

	if gender == "" || ageStr == "" || crowd == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "gender, age, crowd 参数为必填项",
		})
		return
	}

	// 将 age 转换为整数
	age, err := strconv.Atoi(ageStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "age 参数必须是有效的整数",
		})
		return
	}

	// 处理性别参数的兼容情况：支持"男"/"男性"和"女"/"女性"
	dbGender := gender
	if gender == "男" {
		dbGender = "男性"
	} else if gender == "女" {
		dbGender = "女性"
	}

	db := config.DB
	var results []models.NutrientAverage

	query := db.Where("gender = ? AND age = ? AND crowd = ?", dbGender, age, crowd)

	if nutrientName != "" {
		query = query.Where("nutrient_name = ?", nutrientName)
	}

	if err := query.Find(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "查询数据库失败: " + err.Error(),
		})
		return
	}

	// 按地区分组
	groupedData := make(map[string][]models.NutrientAverage)
	for _, item := range results {
		groupedData[item.Region] = append(groupedData[item.Region], item)
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    groupedData,
	})
}

// BatchGetNutrientAverage 批量获取营养素平均值
// @Summary 批量获取营养素平均值
// @Description 根据多组性别、年龄、人群参数批量获取各地区的营养素平均值
// @Tags 营养数据
// @Accept json
// @Produce json
// @Param request body models.BatchQueryRequest true "批量查询请求参数"
// @Success 200 {object} models.BatchQueryResponse "成功返回"
// @Failure 400 {object} map[string]string "参数错误"
// @Failure 500 {object} map[string]string "服务器错误"
// @Router /nutrient/average/batch [post]
func BatchGetNutrientAverage(c *gin.Context) {
	var req models.BatchQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "参数解析失败: " + err.Error(),
		})
		return
	}

	// 处理性别参数兼容并构建查询条件列表
	type queryKey struct {
		Gender string
		Age    int
		Crowd  string
	}

	var queryKeys []queryKey
	keyToOriginalItem := make(map[queryKey]models.BatchQueryItem)

	for _, item := range req.Items {
		dbGender := item.Gender
		if item.Gender == "男" {
			dbGender = "男性"
		} else if item.Gender == "女" {
			dbGender = "女性"
		}

		key := queryKey{Gender: dbGender, Age: item.Age, Crowd: item.Crowd}
		queryKeys = append(queryKeys, key)
		keyToOriginalItem[key] = item
	}

	// 使用 IN 查询一次性获取所有数据
	db := config.DB
	var allResults []models.NutrientAverage

	// 构建 OR 条件查询
	query := db
	for i, key := range queryKeys {
		if i == 0 {
			query = query.Where("gender = ? AND age = ? AND crowd = ?", key.Gender, key.Age, key.Crowd)
		} else {
			query = query.Or("gender = ? AND age = ? AND crowd = ?", key.Gender, key.Age, key.Crowd)
		}
	}

	if req.NutrientName != "" {
		query = query.Where("nutrient_name = ?", req.NutrientName)
	}

	if err := query.Find(&allResults).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "查询数据库失败: " + err.Error(),
		})
		return
	}

	// 将结果按键分组
	keyToResults := make(map[queryKey][]models.NutrientAverage)
	for _, result := range allResults {
		key := queryKey{Gender: result.Gender, Age: result.Age, Crowd: result.Crowd}
		keyToResults[key] = append(keyToResults[key], result)
	}

	// 按请求顺序构建响应
	responseItems := make([]models.BatchQueryResponseItem, len(req.Items))
	for i, item := range req.Items {
		dbGender := item.Gender
		if item.Gender == "男" {
			dbGender = "男性"
		} else if item.Gender == "女" {
			dbGender = "女性"
		}

		key := queryKey{Gender: dbGender, Age: item.Age, Crowd: item.Crowd}
		results, exists := keyToResults[key]

		responseItem := models.BatchQueryResponseItem{
			Request: item,
			Data:    make(map[string][]models.NutrientAverage),
		}

		if exists {
			// 按地区分组
			groupedData := make(map[string][]models.NutrientAverage)
			for _, r := range results {
				groupedData[r.Region] = append(groupedData[r.Region], r)
			}
			responseItem.Data = groupedData
		} else {
			responseItem.Error = "未找到对应数据"
		}

		responseItems[i] = responseItem
	}

	c.JSON(http.StatusOK, models.BatchQueryResponse{
		Code:    200,
		Message: "success",
		Data:    responseItems,
	})
}
