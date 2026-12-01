package controllers

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"net/http"
	"resume-maker/services"
	"strconv"
	"resume-maker/dto"
)

type ResumeController struct {
	Service *services.ResumeService
}

func NewResumeController(service *services.ResumeService) *ResumeController {
	return &ResumeController{
		Service: service,
	}
}

// get all resume
// /api/resumes

func (ctrl *ResumeController) FindAll(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Unauthorized",
		})
		return
	}

	userID, err := bson.ObjectIDFromHex(userIDValue.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid user ID in token",
		})
		return
	}

	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.DefaultQuery("limit", "10"), 10, 64)

	resumes, err := ctrl.Service.FindAll(
		c.Request.Context(),
		userID,
		page,
		limit,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch resumes",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Resumes fetched successfully",
		"data":    resumes,
	})
}


func (ctrl *ResumeController) Create(c *gin.Context) {

	// 1. Get user ID from JWT middleware
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Unauthorized",
		})
		return
	}

	userIDHex, ok := userIDValue.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid user ID",
		})
		return
	}

	userID, err := bson.ObjectIDFromHex(userIDHex)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid user ID in token",
		})
		return
	}

	// 2. Parse request body
	var req dto.CreateResumeRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request body",
			"error":   err.Error(),
		})
		return
	}

	// 3. Call service
	resume, err := ctrl.Service.Create(
		c.Request.Context(),
		userID,
		req,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// 4. Return response
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Resume created successfully",
		"data":    resume,
	})
}

