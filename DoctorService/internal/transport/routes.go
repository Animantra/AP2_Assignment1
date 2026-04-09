package transport // или другой ваш пакет

import (
	transport "github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/transport/http"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, doctorH *transport.DoctorHandler) {
	api := r.Group("/doctors")
	{
		api.POST("", doctorH.RegisterDoctor)
		api.GET("/:id", doctorH.GetDoctor)
		api.GET("", doctorH.GetAllDoctors)
	}
}
