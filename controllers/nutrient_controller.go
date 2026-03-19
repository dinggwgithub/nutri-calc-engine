package controllers

import (
	"net/http"
	"nutrition-goal-system/config"
	"nutrition-goal-system/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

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
	Gender       string                        `json:"gender"`
	Age          int                           `json:"age"`
	Crowd        string                        `json:"crowd"`
	NutrientName string                        `json:"nutrient_name,omitempty"`
	Data         map[string][]models.NutrientAverage `json:"data"`
}

type BatchQueryResponse struct {
	Code    int                   `json:"code"`
	Message string                `json:"message"`
	Data    []BatchQueryResultItem `json:"data"`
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

	age, err := strconv.Atoi(ageStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "age 参数必须是有效的整数",
		})
		return
	}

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

// GetNutrientAverageBatch 批量获取营养素平均值
// @Summary 批量获取营养素平均值
// @Description 批量查询多个群体的营养素平均值，支持一次传入多个(gender, age, crowd)组合
// @Tags 营养数据
// @Accept json
// @Produce json
// @Param request body BatchQueryRequest true "批量查询请求"
// @Success 200 {object} BatchQueryResponse "成功返回"
// @Failure 400 {object} map[string]string "参数错误"
// @Failure 500 {object} map[string]string "服务器错误"
// @Router /nutrient/average/batch [post]
func GetNutrientAverageBatch(c *gin.Context) {
	var req BatchQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数格式错误: " + err.Error(),
		})
		return
	}

	if len(req.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "items 不能为空",
		})
		return
	}

	if len(req.Items) > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "单次查询数量不能超过100条",
		})
		return
	}

	db := config.DB

	type queryKey struct {
		gender       string
		age          int
		crowd        string
		nutrientName string
	}

	normalizedItems := make([]struct {
		original     BatchQueryItem
		normalized   queryKey
	}, len(req.Items))

	genders := make([]string, 0, len(req.Items))
	ages := make([]int, 0, len(req.Items))
	crowds := make([]string, 0, len(req.Items))
	nutrientNames := make([]string, 0)

	genderSet := make(map[string]bool)
	ageSet := make(map[int]bool)
	crowdSet := make(map[string]bool)
	nutrientNameSet := make(map[string]bool)

	for i, item := range req.Items {
		dbGender := item.Gender
		if item.Gender == "男" {
			dbGender = "男性"
		} else if item.Gender == "女" {
			dbGender = "女性"
		}

		normalizedItems[i] = struct {
			original     BatchQueryItem
			normalized   queryKey
		}{
			original: item,
			normalized: queryKey{
				gender:       dbGender,
				age:          item.Age,
				crowd:        item.Crowd,
				nutrientName: item.NutrientName,
			},
		}

		if !genderSet[dbGender] {
			genders = append(genders, dbGender)
			genderSet[dbGender] = true
		}
		if !ageSet[item.Age] {
			ages = append(ages, item.Age)
			ageSet[item.Age] = true
		}
		if !crowdSet[item.Crowd] {
			crowds = append(crowds, item.Crowd)
			crowdSet[item.Crowd] = true
		}
		if item.NutrientName != "" && !nutrientNameSet[item.NutrientName] {
			nutrientNames = append(nutrientNames, item.NutrientName)
			nutrientNameSet[item.NutrientName] = true
		}
	}

	var allResults []models.NutrientAverage
	query := db.Where("gender IN ?", genders).
		Where("age IN ?", ages).
		Where("crowd IN ?", crowds)

	if len(nutrientNames) > 0 {
		query = query.Where("nutrient_name IN ? OR nutrient_name = '' OR nutrient_name IS NULL", nutrientNames)
	}

	if err := query.Find(&allResults).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询数据库失败: " + err.Error(),
		})
		return
	}

	resultMap := make(map[queryKey]map[string][]models.NutrientAverage)
	for _, item := range allResults {
		for _, ni := range normalizedItems {
			if item.Gender == ni.normalized.gender &&
				item.Age == ni.normalized.age &&
				item.Crowd == ni.normalized.crowd {
				
				if ni.normalized.nutrientName != "" && item.NutrientName != ni.normalized.nutrientName {
					continue
				}

				key := ni.normalized
				if resultMap[key] == nil {
					resultMap[key] = make(map[string][]models.NutrientAverage)
				}
				resultMap[key][item.Region] = append(resultMap[key][item.Region], item)
			}
		}
	}

	results := make([]BatchQueryResultItem, len(req.Items))
	for i, ni := range normalizedItems {
		key := ni.normalized
		data := resultMap[key]
		if data == nil {
			data = make(map[string][]models.NutrientAverage)
		}
		results[i] = BatchQueryResultItem{
			Gender:       ni.original.Gender,
			Age:          ni.original.Age,
			Crowd:        ni.original.Crowd,
			NutrientName: ni.original.NutrientName,
			Data:         data,
		}
	}

	c.JSON(http.StatusOK, BatchQueryResponse{
		Code:    200,
		Message: "success",
		Data:    results,
	})
}
