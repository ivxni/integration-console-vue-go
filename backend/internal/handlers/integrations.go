package handlers

import (
	"io"
	"net/http"
	"strconv"
	"time"

	"integration-console/internal/database"
	"integration-console/internal/models"

	"github.com/gin-gonic/gin"
)

func GetIntegrations(c *gin.Context) {
	userID := c.GetInt64("user_id")
	db := database.GetDB()

	rows, err := db.Query(`
		SELECT id, user_id, name, type, endpoint, api_key, status, description, created_at, updated_at 
		FROM integrations WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to fetch integrations"})
		return
	}
	defer rows.Close()

	var integrations []models.Integration
	for rows.Next() {
		var i models.Integration
		var apiKey *string
		var description *string

		err := rows.Scan(&i.ID, &i.UserID, &i.Name, &i.Type, &i.Endpoint, &apiKey, &i.Status, &description, &i.CreatedAt, &i.UpdatedAt)
		if err != nil {
			continue
		}

		if apiKey != nil {
			i.APIKey = *apiKey
		}
		if description != nil {
			i.Description = *description
		}

		integrations = append(integrations, i)
	}

	// return empty array instead of null
	if integrations == nil {
		integrations = []models.Integration{}
	}

	c.JSON(http.StatusOK, integrations)
}

func GetIntegration(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid id"})
		return
	}

	db := database.GetDB()
	var i models.Integration
	var apiKey *string
	var description *string

	err = db.QueryRow(`
		SELECT id, user_id, name, type, endpoint, api_key, status, description, created_at, updated_at 
		FROM integrations WHERE id = $1 AND user_id = $2`, id, userID).
		Scan(&i.ID, &i.UserID, &i.Name, &i.Type, &i.Endpoint, &apiKey, &i.Status, &description, &i.CreatedAt, &i.UpdatedAt)

	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "integration not found"})
		return
	}

	if apiKey != nil {
		i.APIKey = *apiKey
	}
	if description != nil {
		i.Description = *description
	}

	c.JSON(http.StatusOK, i)
}

func CreateIntegration(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req models.CreateIntegrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	db := database.GetDB()
	var id int64
	err := db.QueryRow(`
		INSERT INTO integrations (user_id, name, type, endpoint, api_key, description, status) 
		VALUES ($1, $2, $3, $4, $5, $6, 'active') RETURNING id`,
		userID, req.Name, req.Type, req.Endpoint, req.APIKey, req.Description).Scan(&id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to create integration"})
		return
	}

	now := time.Now()

	c.JSON(http.StatusCreated, models.Integration{
		ID:          id,
		UserID:      userID,
		Name:        req.Name,
		Type:        req.Type,
		Endpoint:    req.Endpoint,
		APIKey:      req.APIKey,
		Status:      "active",
		Description: req.Description,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
}

func UpdateIntegration(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid id"})
		return
	}

	var req models.UpdateIntegrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	db := database.GetDB()

	// check if integration belongs to user
	var exists int
	db.QueryRow("SELECT 1 FROM integrations WHERE id = $1 AND user_id = $2", id, userID).Scan(&exists)
	if exists != 1 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "integration not found"})
		return
	}

	_, err = db.Exec(`
		UPDATE integrations 
		SET name = COALESCE(NULLIF($1, ''), name),
		    type = COALESCE(NULLIF($2, ''), type),
		    endpoint = COALESCE(NULLIF($3, ''), endpoint),
		    api_key = COALESCE(NULLIF($4, ''), api_key),
		    status = COALESCE(NULLIF($5, ''), status),
		    description = COALESCE(NULLIF($6, ''), description),
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $7 AND user_id = $8`,
		req.Name, req.Type, req.Endpoint, req.APIKey, req.Status, req.Description, id, userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to update integration"})
		return
	}

	// fetch updated record
	GetIntegration(c)
}

func DeleteIntegration(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid id"})
		return
	}

	db := database.GetDB()
	result, err := db.Exec("DELETE FROM integrations WHERE id = $1 AND user_id = $2", id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to delete integration"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "integration not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "integration deleted"})
}

func GetStats(c *gin.Context) {
	userID := c.GetInt64("user_id")
	db := database.GetDB()

	var stats models.Stats

	db.QueryRow("SELECT COUNT(*) FROM integrations WHERE user_id = $1", userID).Scan(&stats.TotalIntegrations)
	db.QueryRow("SELECT COUNT(*) FROM integrations WHERE user_id = $1 AND status = 'active'", userID).Scan(&stats.ActiveIntegrations)
	db.QueryRow("SELECT COUNT(*) FROM integrations WHERE user_id = $1 AND status = 'error'", userID).Scan(&stats.ErrorIntegrations)

	// mock request count for demo purposes
	stats.TotalRequests = stats.TotalIntegrations * 42

	c.JSON(http.StatusOK, stats)
}

// TestIntegration makes a real HTTP request to the integration endpoint
func TestIntegration(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid id"})
		return
	}

	db := database.GetDB()
	var endpoint string
	var apiKey *string

	err = db.QueryRow(`SELECT endpoint, api_key FROM integrations WHERE id = $1 AND user_id = $2`, id, userID).
		Scan(&endpoint, &apiKey)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "integration not found"})
		return
	}

	// make the actual HTTP request
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "invalid endpoint URL",
		})
		return
	}

	// add api key header if available
	if apiKey != nil && *apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+*apiKey)
	}

	startTime := time.Now()
	resp, err := client.Do(req)
	duration := time.Since(startTime).Milliseconds()

	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success":     false,
			"error":       err.Error(),
			"duration_ms": duration,
		})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// limit response body size for display
	bodyStr := string(body)
	if len(bodyStr) > 2000 {
		bodyStr = bodyStr[:2000] + "... (truncated)"
	}

	c.JSON(http.StatusOK, gin.H{
		"success":     resp.StatusCode >= 200 && resp.StatusCode < 300,
		"status_code": resp.StatusCode,
		"duration_ms": duration,
		"body":        bodyStr,
	})
}
