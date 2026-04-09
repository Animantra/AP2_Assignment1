package transport

import (
	"errors"
	"net/http"

	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/domain"
	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/transport/dto"
	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/usecase"
	"github.com/gin-gonic/gin"
)

type AppointmentHandler struct {
	usecase usecase.AppointmentUC
}

func NewAppointmentHandler(usecase usecase.AppointmentUC) *AppointmentHandler {
	return &AppointmentHandler{
		usecase: usecase,
	}
}

func (h *AppointmentHandler) RegisterAppointment(c *gin.Context) {
	var req dto.AppointmentDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input: " + err.Error()})
		return
	}

	appointment := req.ToDomain()

	err := h.usecase.Create(c.Request.Context(), appointment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.FromDomain(appointment))
}

func (h *AppointmentHandler) GetAppointment(c *gin.Context) {
	id := c.Param("id")
	appointment, err := h.usecase.GetById(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, err) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
	}

	c.JSON(http.StatusOK, appointment)

}

func (h *AppointmentHandler) GetAllAppointments(c *gin.Context) {
	appointments, err := h.usecase.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, appointments)

}

func (h *AppointmentHandler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")

	type UpdateStatusInput struct {
		Status domain.Status `json:"status" binding:"required"`
	}

	var input UpdateStatusInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	newStatus := domain.Status(input.Status)

	err := h.usecase.UpdateStatus(c.Request.Context(), id, newStatus)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Status updated successfully"})
}
