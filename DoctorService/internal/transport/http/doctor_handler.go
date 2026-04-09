package transport

import (
	"errors"
	"net/http"
	"time"

	"github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/transport/dto"
	"github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/usecase"
	"github.com/gin-gonic/gin"
)

type DoctorHandler struct {
	usecase usecase.DoctorUC
}

func NewDoctorHandler(usecase usecase.DoctorUC) *DoctorHandler {
	return &DoctorHandler{
		usecase: usecase,
	}
}

func (h *DoctorHandler) RegisterDoctor(c *gin.Context) {
	var req dto.DoctorDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed: " + err.Error()})
		return
	}

	doctor := req.ToDomain()

	err := h.usecase.Create(c.Request.Context(), doctor)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.FromDoctorDomain(doctor))
}

func (h *DoctorHandler) GetDoctor(c *gin.Context) {
	id := c.Param("id")
	doctor, err := h.usecase.GetById(c.Request.Context(), id)

	if doctor == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "doctor not found"})
		return
	}

	if err != nil {
		if errors.Is(err, err) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
	}

	c.JSON(http.StatusOK, doctor)

}

func (h *DoctorHandler) GetAllDoctors(c *gin.Context) {
	time.Sleep(1 * time.Second)

	doctors, err := h.usecase.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, doctors)

}
