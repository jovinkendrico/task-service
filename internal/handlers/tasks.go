package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"task-service/internal/database"
	"task-service/internal/models"

	"github.com/gin-gonic/gin"
)

func GetTasks(c *gin.Context) {
	userID := c.GetInt("user_id")

	rows, err := database.DB.Query(
		"SELECT id, user_id, title, description, status, priority, due_date, created_at, updated_at FROM tasks WHERE user_id = ? ORDER BY created_at DESC",
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tasks"})
		return
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		var dueDate sql.NullTime
		err := rows.Scan(
			&task.ID, &task.UserID, &task.Title, &task.Description,
			&task.Status, &task.Priority, &dueDate, &task.CreatedAt, &task.UpdatedAt,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan task"})
			return
		}
		if dueDate.Valid {
			task.DueDate = &dueDate.Time
		}
		tasks = append(tasks, task)
	}

	c.JSON(http.StatusOK, tasks)
}

func CreateTask(c *gin.Context) {
	userID := c.GetInt("user_id")
	var req models.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set default priority if not provided
	if req.Priority == "" {
		req.Priority = "medium"
	}

	result, err := database.DB.Exec(
		"INSERT INTO tasks (user_id, title, description, priority, due_date) VALUES (?, ?, ?, ?, ?)",
		userID, req.Title, req.Description, req.Priority, req.DueDate,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task"})
		return
	}

	taskID, _ := result.LastInsertId()
	now := time.Now()

	task := models.Task{
		ID:          int(taskID),
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Status:      "pending",
		Priority:    req.Priority,
		DueDate:     req.DueDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	c.JSON(http.StatusCreated, task)
}

func UpdateTask(c *gin.Context) {
	userID := c.GetInt("user_id")
	taskID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	var req models.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if task exists and belongs to user
	var existingTask models.Task
	err = database.DB.QueryRow(
		"SELECT id, user_id, title, description, status, priority, due_date, created_at, updated_at FROM tasks WHERE id = ? AND user_id = ?",
		taskID, userID,
	).Scan(
		&existingTask.ID, &existingTask.UserID, &existingTask.Title, &existingTask.Description,
		&existingTask.Status, &existingTask.Priority, &existingTask.DueDate, &existingTask.CreatedAt, &existingTask.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Update only provided fields
	if req.Title != "" {
		existingTask.Title = req.Title
	}
	if req.Description != "" {
		existingTask.Description = req.Description
	}
	if req.Status != "" {
		existingTask.Status = req.Status
	}
	if req.Priority != "" {
		existingTask.Priority = req.Priority
	}
	if req.DueDate != nil {
		existingTask.DueDate = req.DueDate
	}

	existingTask.UpdatedAt = time.Now()

	_, err = database.DB.Exec(
		"UPDATE tasks SET title = ?, description = ?, status = ?, priority = ?, due_date = ?, updated_at = ? WHERE id = ? AND user_id = ?",
		existingTask.Title, existingTask.Description, existingTask.Status,
		existingTask.Priority, existingTask.DueDate, existingTask.UpdatedAt, taskID, userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task"})
		return
	}

	c.JSON(http.StatusOK, existingTask)
}

func DeleteTask(c *gin.Context) {
	userID := c.GetInt("user_id")
	taskID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	result, err := database.DB.Exec(
		"DELETE FROM tasks WHERE id = ? AND user_id = ?",
		taskID, userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete task"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
} 