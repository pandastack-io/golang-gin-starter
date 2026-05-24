package main

import (
"net/http"
"os"
"time"

"github.com/gin-gonic/gin"
)

type User struct {
ID   int    `json:"id"`
Name string `json:"name"`
}

func main() {
port := os.Getenv("PORT")
if port == "" {
port = "8080"
}

r := gin.Default()

r.GET("/", func(c *gin.Context) {
c.JSON(http.StatusOK, gin.H{"message": "Hello from PandaStack!", "status": "ok"})
})

r.GET("/health", func(c *gin.Context) {
c.JSON(http.StatusOK, gin.H{"status": "healthy", "timestamp": time.Now().UTC()})
})

r.GET("/api/users", func(c *gin.Context) {
users := []User{{ID: 1, Name: "Alice"}, {ID: 2, Name: "Bob"}}
c.JSON(http.StatusOK, gin.H{"users": users})
})

r.Run(":" + port)
}
