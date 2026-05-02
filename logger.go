package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const AccessToken = "UNAVAILABLE_DUE_TO_REGISTRATION_ERROR"

func Log(stack, level, pkg, message string) {
	payload := map[string]string{
		"stack":   stack,
		"level":   level,
		"package": pkg,
		"message": message,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		fmt.Println("[LOCAL LOG] Error marshalling log data:", err)
		return
	}

	req, _ := http.NewRequest("POST", "http://20.207.122.201/evaluation-service/logs", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+AccessToken)

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)

	if err != nil {
		fmt.Printf("[LOCAL LOG - FAILED TO SEND] %s | %s | %s\n", level, pkg, message)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		fmt.Printf("[LOCAL LOG - REJECTED HTTP %d] %s | %s | %s\n", resp.StatusCode, level, pkg, message)
		return
	}

	fmt.Printf("[Sent Log] %s | %s | %s\n", level, pkg, message)
}

func EvaluationLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		msg := fmt.Sprintf("Incoming request to %s", c.Request.URL.Path)
		Log("backend", "info", "route", msg)

		c.Next()

		if len(c.Errors) > 0 {
			errorMsg := fmt.Sprintf("Request failed: %v", c.Errors.String())
			Log("backend", "error", "handler", errorMsg)
		}
	}
}
