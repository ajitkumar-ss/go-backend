package controllers

import (
	"context"
	"net/http"
	"time"

	"go-backend/config"
	"go-backend/models"

	"github.com/gin-gonic/gin"
)


func AddUser(c *gin.Context) {
	var user models.User

	// Bind JSON body to struct
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now()	
	user.ID = "User" + "-" + now.Format("02012006150405")
	user.CreatedAt = now
	user.UpdatedAt = now

	collection := config.GetCollection("users")
	_, err := collection.InsertOne(context.Background(), user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert user"})
		return
	}

	// c.JSON(http.StatusOK, gin.H{"message": "User added successfully ✅"})
	c.JSON(http.StatusOK, gin.H{
		"response": true,
		"message": "User add successfully ✅",
		"data": user,
	})
}

// func GetUsers(c *gin.Context) {
// 	collection := config.GetCollection("users")

// 	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
// 	defer cancel()

// 	cursor, err := collection.Find(ctx, map[string]interface{}{})
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}
// 	defer cursor.Close(ctx)

// 	var users []models.User
// 	if err := cursor.All(ctx, &users); err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, users)
// }

func GetUsers(c *gin.Context) {
	collection := config.GetCollection("users")

	// Parse query params or body for pagination
	var req struct {
		Pagination bool `json:"pagination"`
		Page       int  `json:"page"`
		Limit      int  `json:"limit"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		// if query params are used instead of JSON body
		req.Pagination = c.DefaultQuery("pagination", "false") == "true"
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
		req.Page = page
		req.Limit = limit
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var users []models.User

	findOptions := options.Find()

	// Apply pagination only if true
	if req.Pagination {
		skip := int64((req.Page - 1) * req.Limit)
		limit := int64(req.Limit)
		findOptions.SetSkip(skip)
		findOptions.SetLimit(limit)
	}

	cursor, err := collection.Find(ctx, bson.M{}, findOptions)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &users); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Count total documents for pagination info
	total, _ := collection.CountDocuments(ctx, bson.M{})

	response := gin.H{
		"response": true,
		"message":  "Users fetched successfully ✅",
		"data":     users,
	}

	if req.Pagination {
		response["pagination"] = gin.H{
			"current_page": req.Page,
			"per_page":     req.Limit,
			"total_items":  total,
			"total_pages":  int(math.Ceil(float64(total) / float64(req.Limit))),
		}
	}

	c.JSON(http.StatusOK, response)
}

