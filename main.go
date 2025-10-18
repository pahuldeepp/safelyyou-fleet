package main

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"safelyyou-fleet/models"
)

var store = make(map[string]*models.Device)

// Load all devices from CSV
func loadDevices(path string) {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	_, _ = reader.Read() // skip header if present

	for {
		record, err := reader.Read()
		if err != nil {
			break
		}
		store[record[0]] = &models.Device{ID: record[0]}
	}
	fmt.Printf("Loaded %d devices\n", len(store))
}

// POST /api/v1/devices/:device_id/heartbeat
func PostHeartbeat(c *gin.Context) {
	id := c.Param("device_id")
	var req struct {
		SentAt time.Time `json:"sent_at"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	device, ok := store[id]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
		return
	}

	device.AddHeartbeat(req.SentAt)
	c.Status(http.StatusNoContent)
}

// POST /api/v1/devices/:device_id/stats
func PostStats(c *gin.Context) {
	id := c.Param("device_id")
	var req struct {
		SentAt     time.Time `json:"sent_at"`
		UploadTime int64     `json:"upload_time"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	device, ok := store[id]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
		return
	}

	device.AddUploadTime(req.SentAt, req.UploadTime)
	c.Status(http.StatusNoContent)
}

// GET /api/v1/devices/:device_id/stats
func GetStats(c *gin.Context) {
	id := c.Param("device_id")
	device, ok := store[id]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
		return
	}

	stats := gin.H{
		"uptime":          device.CalculateUptime(),
		"avg_upload_time": device.AverageUploadTime().String(),
	}

	c.JSON(http.StatusOK, stats)
}

func main() {
	loadDevices("devices.csv")

	r := gin.Default()
	api := r.Group("/api/v1")
	{
		api.POST("/devices/:device_id/heartbeat", PostHeartbeat)
		api.POST("/devices/:device_id/stats", PostStats)
		api.GET("/devices/:device_id/stats", GetStats)
	}

	fmt.Println("Server running on http://localhost:8080")
	r.Run(":8080")
}
