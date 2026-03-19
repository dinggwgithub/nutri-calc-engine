package controllers

import (
	"net/http"
	"nutrition-goal-system/config"
	"nutrition-goal-system/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

// normalizeGender 规范化性别参数
func normalizeGender(gender string) string {
	if gender == "男" {
		return "男性"
	}
	if gender == "女" {
		return "女性"
	}
	return gender
}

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
	dbGender := normalizeGender(gender)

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
// @Description 一次传入多个 (gender, age, crowd) 组合，批量返回各群体的平均摄入量，结果按请求顺序返回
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
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	db := config.DB

	// 构建复合条件查询，使用 IN 查询优化性能
	// 创建临时查询条件
	type queryKey struct {
		Gender string
		Age    int
		Crowd  string
	}

	// 收集所有查询条件并规范化性别
	queryMap := make(map[queryKey]int) // key -> 原始索引
	var genders []string
	var ages []int
	var crowds []string

	for i, item := range req.Items {
		normalizedGender := normalizeGender(item.Gender)
		key := queryKey{
			Gender: normalizedGender,
			Age:    item.Age,
			Crowd:  item.Crowd,
		}
		queryMap[key] = i
		genders = append(genders, normalizedGender)
		ages = append(ages, item.Age)
		crowds = append(crowds, item.Crowd)
	}

	// 使用 IN 查询一次性获取所有数据
	var results []models.NutrientAverage
	query := db.Where("gender IN ? AND age IN ? AND crowd IN ?", genders, ages, crowds)

	if req.NutrientName != "" {
		query = query.Where("nutrient_name = ?", req.NutrientName)
	}

	if err := query.Find(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "查询数据库失败: " + err.Error(),
		})
		return
	}

	// 初始化结果数组，保持与请求相同的顺序
	responseData := make([]models.BatchQueryResult, len(req.Items))
	for i, item := range req.Items {
		responseData[i] = models.BatchQueryResult{
			Gender: item.Gender,
			Age:    item.Age,
			Crowd:  item.Crowd,
			Data:   make(map[string][]models.NutrientAverage),
		}
	}

	// 将查询结果分配到对应的位置
	for _, item := range results {
		key := queryKey{
			Gender: item.Gender,
			Age:    item.Age,
			Crowd:  item.Crowd,
		}
		if idx, exists := queryMap[key]; exists {
			responseData[idx].Data[item.Region] = append(responseData[idx].Data[item.Region], item)
		}
	}

	c.JSON(http.StatusOK, models.BatchQueryResponse{
		Code:    200,
		Message: "success",
		Data:    responseData,
	})
}
