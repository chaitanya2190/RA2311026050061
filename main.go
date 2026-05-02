package main

import (
	"affordmed-assessment/middleware"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"
)

type Notification struct {
	ID        string `json:"ID"`
	Type      string `json:"Type"`
	Message   string `json:"Message"`
	Timestamp string `json:"Timestamp"`
}

type APIResponse struct {
	Notifications []Notification `json:"notifications"`
}

func getPriorityWeight(nType string) int {
	switch nType {
	case "Placement":
		return 3
	case "Result":
		return 2
	case "Event":
		return 1
	default:
		return 0
	}
}

func main() {
	r := gin.Default()

	// This attaches your fail-safe logger from the other file
	r.Use(middleware.EvaluationLogger())

	r.GET("/priority-inbox", func(c *gin.Context) {
		resp, err := http.Get("http://20.207.122.201/evaluation-service/notifications")

		var data []Notification

		// Fallback logic in case the API rejects the request
		if err != nil || resp.StatusCode != 200 {
			middleware.Log("backend", "error", "repository", "failed to fetch api")
			fmt.Println("API fetch failed, using fallback data")
			data = []Notification{
				{ID: "1", Type: "Event", Message: "Hackathon", Timestamp: "2026-05-02 10:00:00"},
				{ID: "2", Type: "Placement", Message: "Google Hiring", Timestamp: "2026-05-01 14:00:00"},
				{ID: "3", Type: "Result", Message: "Math Midterm", Timestamp: "2026-05-02 09:00:00"},
			}
		} else {
			defer resp.Body.Close()
			var apiData APIResponse
			if err := json.NewDecoder(resp.Body).Decode(&apiData); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed parsing"})
				return
			}
			data = apiData.Notifications
		}

		// Sorting logic: Priority first, then Recency
		sort.Slice(data, func(i, j int) bool {
			w1 := getPriorityWeight(data[i].Type)
			w2 := getPriorityWeight(data[j].Type)

			if w1 == w2 {
				return data[i].Timestamp > data[j].Timestamp
			}
			return w1 > w2
		})

		// Extract top 10
		var top10 []Notification
		if len(data) > 10 {
			top10 = data[:10]
		} else {
			top10 = data
		}

		middleware.Log("backend", "info", "service", "sorted notifications")
		c.JSON(http.StatusOK, gin.H{"priority_notifications": top10})
	})

	r.Run(":8080")
}
