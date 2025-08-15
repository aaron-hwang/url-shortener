package handler

import (
	"net/http"

	"github.com/aaron-hwang/url-shortener-go-test/shorten"
	"github.com/aaron-hwang/url-shortener-go-test/store"
	"github.com/gin-gonic/gin"
)

type URLCreationRequest struct {
	LongURL string `json:"long_url" binding:"required"`
	UserID  string `json:"user_id" binding:"required"`
}

func CreateShortURL(c *gin.Context) {
	var createRequest URLCreationRequest
	if err := c.ShouldBindJSON(&createRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	shortURL := shorten.ShortenURL(createRequest.LongURL, createRequest.UserID)
	store.SaveURLMapping(shortURL, createRequest.LongURL, createRequest.UserID)

	c.JSON(200, gin.H{
		"message":   "Short URL created.",
		"short_url": "http://localhost:9808/" + shortURL,
	})
}

func ShortURLRedirect(c *gin.Context) {
	short := c.Param("shortURL")
	initial := store.GetOriginalURL(short)
	c.Redirect(http.StatusFound, initial)
}
