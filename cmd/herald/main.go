package main

import (
	"net/http"

	"github.com/cipherbullet/herald/internal/alertmanager"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.HandleMethodNotAllowed = true

	r.GET("/healthz", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	h := alertmanager.NewHandler()
	r.POST("/v1/alerts", h.ReceiveWebhook)

	r.Run(":8080")
}
