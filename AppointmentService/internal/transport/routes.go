package transport // или другой ваш пакет

import (
	transport "github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/transport/http"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, appointmentH *transport.AppointmentHandler) {
	api := r.Group("/appointments")
	{
		api.POST("", appointmentH.RegisterAppointment)
		api.GET("/:id", appointmentH.GetAppointment)
		api.GET("", appointmentH.GetAllAppointments)
		api.PATCH("/:id", appointmentH.UpdateStatus)
	}
}
