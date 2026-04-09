package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/config"
	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/client"
	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/repository"
	transport "github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/transport"
	handler "github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/transport/http"
	"github.com/Animantra/advanced-programming-2/assingment1/appointmentservice/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	ginprometheus "github.com/zsais/go-gin-prometheus"
)

func main() {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Println("Warning: .env file not found, using system env")
	}

	dbClient := config.ConnectDB()

	doctorURL := os.Getenv("DOCTOR_SERVICE_URL")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	router := gin.Default()

	doctorClient := client.NewDoctorClient(doctorURL)

	appointmentRepo := repository.NewAppointmentRepository(dbClient, doctorClient)

	appointmentUC := usecase.NewAppointmentUseCase(appointmentRepo)

	appointmentHandler := handler.NewAppointmentHandler(appointmentUC)

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	p := ginprometheus.NewPrometheus("gin")
	p.MetricsPath = ""
	p.Use(router)

	transport.RegisterRoutes(router, appointmentHandler)

	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Fatal(http.ListenAndServe(":9091", nil))
	}()

	port := "8081"
	log.Printf("Server starting on port %s", port)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down gracefully...")

	disconnectCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := dbClient.Disconnect(disconnectCtx); err != nil {
		log.Fatalf("MongoDB Disconnect Error: %v", err)
	}

	log.Println("Database connection closed. Goodbye!")

}
