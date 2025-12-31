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
	Word_Count int `json:"word_count"`
}

var library []book

func main(){
	file, err := os.Open("book.json")
	if err != nil {
		log.Fatalf("Error: Could not find library.json: %v", err)
	}

	defer file.Close()

	byteValue, err := io.ReadAll(file)
	if err != nil{
		log.Fatalf("Could not read file data: %v", err)
	}

	err = json.Unmarshal(byteValue, &library)
	if err != nil{
		log.Fatalf("Error: JSON structure mismatch: %v", err)
	}

	router := gin.Default()

	router.GET("/bookid", getBookID)
	router.GET("/title", getBookTitle)
	router.GET("/author", getBookAuthor)
	router.GET("/genre", getBookGenre)
	router.GET("/wordcount", getBookWordCount)

	router.Run("localhost:8080")
}

func getBookID(c *gin.Context) {
    idStr := c.Query("id") 

    searchID, err := strconv.ParseFloat(idStr, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
        return
    }

    for _, b := range library {
        if b.ID == searchID {
            c.IndentedJSON(http.StatusOK, b)
            return
        }
    }
    c.JSON(http.StatusNotFound, gin.H{"message": "Book not found"})
}

func getBookGenre(c *gin.Context) {
    query := c.Query("genre")
    var foundBooks []book 

    for _, b := range library {
        if strings.ToLower(b.Genre) == strings.ToLower(query) {
            foundBooks = append(foundBooks, b) 
        }
    }

    if len(foundBooks) > 0 {
        c.IndentedJSON(http.StatusOK, foundBooks) 
    } else {
        c.JSON(http.StatusNotFound, gin.H{"message": "Genre not found"})
    }
}

func getBookTitle(c *gin.Context) {
    id := c.Query("title")
    var foundBooks []book

    for _, b := range library {
        if strings.ToLower(b.Title) == strings.ToLower(id) {
            foundBooks = append(foundBooks, b)
        }
    } 

    if len(foundBooks) > 0 {
        c.IndentedJSON(http.StatusOK, foundBooks)
    } else {
        c.JSON(http.StatusNotFound, gin.H{"message": "Title not found"})
    }
} 

func getBookAuthor(c *gin.Context) {
    id := c.Query("author")
    var foundBooks []book

    for _, b := range library {
        if strings.ToLower(b.Author) == strings.ToLower(id) {
            foundBooks = append(foundBooks, b)
        }
    } 

    if len(foundBooks) > 0 {
        c.IndentedJSON(http.StatusOK, foundBooks)
    } else {
        c.JSON(http.StatusNotFound, gin.H{"message": "Author not found"})
    }
} 
func getBookWordCount(c *gin.Context) {
    minStr := c.Query("min")
    minVal, err := strconv.Atoi(minStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid number format"})
        return
    }

    var longBooks []book
    for _, b := range library {
        if b.Word_Count >= minVal {
            longBooks = append(longBooks, b)
        }
    }
    c.IndentedJSON(http.StatusOK, longBooks)
} 
