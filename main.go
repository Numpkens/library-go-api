package main

import (
	"io"
	"os"
	"log"
	"github.com/gin-gonic/gin"
	"encoding/json"
	"strings"
	"strconv"
	"net/http"
)

type book struct {
	ID float64 `json:"id"`
	Title string `json:"title"`
	Author string `json:"author"`
	Genre string `json:"genre"`
	Word_Count int 'json:"word_count"'
}

var library []book

func main(){
	file, err := os.Open("books.json")
	if err != nil {
		log.Fatalf("Error: Could not find books.json: %v", err)
	}

	defer file.Close()

	byteValue, err := io.ReadAll(file)
	if err != nil{
		log.Fatalf("Could not read file data: %v", err)
	}

	err = json.Unmarshal(byteValue, &books)
	if err != nil{
		log.Fatalf("Error: JSON structure mismatch: %v", err)
	}

	router := gin.Default()

	router.GET("/bookid", getBookId)
	router.GET("/title", getBookTitle)
	router.GET("/author", getBookAuthor)
	router.GET("/genre", getBookGenre)
	router.GET("/wordcount", getBookWordCount)

	router.Run("/localhost:8080")
}

func getBookID(c *gin.Context){
	id := c.Query("books")

	for _, b := range books {
		if strings.ToLower(b.ID) == strings.ToLOwer(id) {
			c.IndentedJSON(http.StatusOK, b)
			return
		}
	}
}

func getBookGenre(c *gin.Context){
	id := c.Query("books")

	for _, b := range books {
		if strings.ToLower(b.ID) == strings.ToLOwer(id) {
			c.IndentedJSON(http.StatusOK, b)
			return
		}
	}
}

func getBookTitle(c *gin.Context){
	id := c.Query("books")

	for _, b := range books {
		if strings.ToLower(b.ID) == strings.ToLOwer(id) {
			c.IndentedJSON(http.StatusOK, b)
			return
		}
	}
}

func getBookAuthor(c *gin.Context){
	id := c.Query("books")

	for _, b := range books {
		if strings.ToLower(b.ID) == strings.ToLOwer(id) {
			c.IndentedJSON(http.StatusOK, b)
			return
		}
	}
}

func getBookWordCount(c *gin.Context){
	id := c.Query("books")

	for _, b := range books {
		if strings.ToLower(b.ID) == strings.ToLOwer(id) {
			c.IndentedJSON(http.StatusOK, b)
			return
		}
	}
}

	c.JSON(http.StatusNotFound, gin.H{"message": "Requested information not found"} 
