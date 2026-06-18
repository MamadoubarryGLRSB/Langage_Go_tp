package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Task représente une tâche de notre todo list.
type Task struct {
	ID          string `json:"id"`
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
}

// TaskUpdate sert au PUT : seuls les champs envoyés dans le JSON sont modifiés.
type TaskUpdate struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Done        *bool   `json:"done"`
}

// Stockage en mémoire : une map pour retrouver une tâche rapidement par ID.
var tasks = make(map[string]Task)

const apiKey = "super-secret-key"

// initSampleTasks charge quelques tâches de départ pour tester l'API.
func initSampleTasks() {
	samples := []Task{
		{ID: "1", Title: "Apprendre Gin", Description: "Comprendre les routes et middlewares", Done: false},
		{ID: "2", Title: "Faire les TPs Go", Description: "Terminer exercice 5b", Done: false},
		{ID: "3", Title: "Réviser la concurrence", Description: "Goroutines, WaitGroup, canaux", Done: true},
	}
	for _, t := range samples {
		tasks[t.ID] = t
	}
}

// LoggerMiddleware affiche les infos de chaque requête entrante.
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		log.Printf(
			"[%s] %s %s | IP: %s | %v",
			start.Format("2006-01-02 15:04:05"),
			c.Request.Method,
			c.Request.URL.Path,
			c.ClientIP(),
			time.Since(start),
		)
	}
}

// AuthMiddleware vérifie la clé API pour protéger POST, PUT et DELETE.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("X-API-KEY")
		if key != apiKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "clé API invalide ou manquante",
			})
			return
		}
		c.Next()
	}
}

// getTasks : GET /tasks — retourne toutes les tâches.
func getTasks(c *gin.Context) {
	list := make([]Task, 0, len(tasks))
	for _, task := range tasks {
		list = append(list, task)
	}
	c.JSON(http.StatusOK, list)
}

// getTask : GET /tasks/:id — retourne une tâche par son ID.
func getTask(c *gin.Context) {
	id := c.Param("id")
	task, found := tasks[id]
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "tâche introuvable"})
		return
	}
	c.JSON(http.StatusOK, task)
}

// createTask : POST /tasks — crée une nouvelle tâche.
func createTask(c *gin.Context) {
	var newTask Task
	if err := c.ShouldBindJSON(&newTask); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "JSON invalide ou champ title manquant",
			"details": err.Error(),
		})
		return
	}

	newTask.ID = uuid.New().String()
	newTask.Done = false
	tasks[newTask.ID] = newTask

	c.JSON(http.StatusCreated, newTask)
}

// updateTask : PUT /tasks/:id — met à jour uniquement les champs envoyés.
func updateTask(c *gin.Context) {
	id := c.Param("id")
	task, found := tasks[id]
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "tâche introuvable"})
		return
	}

	var update TaskUpdate
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "JSON invalide",
			"details": err.Error(),
		})
		return
	}

	if update.Title != nil {
		task.Title = *update.Title
	}
	if update.Description != nil {
		task.Description = *update.Description
	}
	if update.Done != nil {
		task.Done = *update.Done
	}

	tasks[id] = task
	c.JSON(http.StatusOK, task)
}

// deleteTask : DELETE /tasks/:id — supprime une tâche.
func deleteTask(c *gin.Context) {
	id := c.Param("id")
	if _, found := tasks[id]; !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "tâche introuvable"})
		return
	}

	delete(tasks, id)
	c.Status(http.StatusNoContent)
}

func main() {
	initSampleTasks()

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(LoggerMiddleware())

	// GET accessibles sans clé API.
	router.GET("/tasks", getTasks)
	router.GET("/tasks/:id", getTask)

	// POST, PUT, DELETE protégés par AuthMiddleware.
	protected := router.Group("/")
	protected.Use(AuthMiddleware())
	{
		protected.POST("/tasks", createTask)
		protected.PUT("/tasks/:id", updateTask)
		protected.DELETE("/tasks/:id", deleteTask)
	}

	addr := ":8081"
	fmt.Printf("API Todo Gin démarrée sur http://localhost%s\n", addr)
	fmt.Println("Clé API pour POST/PUT/DELETE : super-secret-key (header X-API-KEY)")

	if err := router.Run(addr); err != nil {
		log.Fatalf("impossible de démarrer le serveur: %v", err)
	}
}
