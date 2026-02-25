package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

var (
	debugLevel string
)

func init() {
	if err := godotenv.Load("../.env"); err != nil {
		log.Fatal("Error loading .env file")
	}
}

func main() {
	fmt.Println("Program started")
	r := gin.Default()

	if err := r.Run("localhost:8080"); err != nil {
		log.Fatal(err)
	}
}
