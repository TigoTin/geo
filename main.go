package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化地理数据
	if err := initGeoData(); err != nil {
		log.Fatalf("Failed to initialize geo data: %v", err)
	}

	// 创建Gin路由器
	r := gin.Default()

	// 配置CORS中间件（如果需要）
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// 健康检查接口
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "geo-api",
		})
	})

	// 逆地理编码接口
	r.GET("/regeo/", handleRegeo)

	// 启动服务器
	log.Println("Starting server on port 8890...")
	if err := r.Run(":8890"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// 处理逆地理编码请求
func handleRegeo(c *gin.Context) {
	// 获取查询参数
	latStr := c.Query("latitude")
	lonStr := c.Query("longitude")
	path := c.DefaultQuery("path", "")

	// 验证必需参数
	if latStr == "" || lonStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "latitude and longitude parameters are required",
		})
		return
	}

	// 转换坐标参数
	latitude, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid latitude parameter",
		})
		return
	}

	longitude, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid longitude parameter",
		})
		return
	}

	// 执行逆地理编码
	result := regeo(latitude, longitude, path)

	// 返回结果
	c.JSON(http.StatusOK, result)
}
