package alertmanager

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) ReceiveWebhook(c *gin.Context) {
	var p Payload
	if err := c.ShouldBindJSON(&p); err != nil {
		log.Printf("Error decoding JSON payload: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON payload"})
		return
	}

	for _, alert := range p.Alerts {
		log.Printf("Received alert: Status=%s, Labels=%v, Annotations=%v, StartsAt=%s, Fingerprint=%s",
			alert.Status, alert.Labels, alert.Annotations, alert.StartsAt, alert.Fingerprint)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Alerts received"})
}
