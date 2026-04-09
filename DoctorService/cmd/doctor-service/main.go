package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Animantra/advanced-programming-2/assingment1/doctorservice/config"
	"github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/repository"
	transport "github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/transport"
	handler "github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/transport/http"
	"github.com/Animantra/advanced-programming-2/assingment1/doctorservice/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	ginprometheus "github.com/zsais/go-gin-prometheus"
)

func main() {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Println("Warning: .env file not found, using system env")
	}

	client := config.ConnectDB()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	router := gin.Default()

	doctorRepo := repository.NewDoctorRepository(client)
	doctorUC := usecase.NewDoctorUseCase(doctorRepo)

	doctorHandler := handler.NewDoctorHandler(doctorUC)

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	p := ginprometheus.NewPrometheus("gin")
	p.MetricsPath = ""
	p.Use(router)

	transport.RegisterRoutes(router, doctorHandler)

	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Fatal(http.ListenAndServe(":9092", nil))
	}()

	port := "8080"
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

	if err := client.Disconnect(disconnectCtx); err != nil {
		log.Fatalf("MongoDB Disconnect Error: %v", err)
	}

	log.Println("Database connection closed. Goodbye!")

}
