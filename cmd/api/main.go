package main

import (
	// "context"
	"net/http"
	// "os"
	// "os/signal"
	// "syscall"

	"github.com/yusufUcps/Feruna/configs"
	"github.com/yusufUcps/Feruna/internal"
	// "github.com/yusufUcps/Feruna/internal"
	"github.com/yusufUcps/Feruna/internal/infrastructure/database"
	"github.com/yusufUcps/Feruna/internal/pkg/cloudinary"
	"github.com/yusufUcps/Feruna/internal/pkg/openai"
	"github.com/yusufUcps/Feruna/internal/pkg/jwt"

	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/sirupsen/logrus"
)

func main() {
	// Load configuration
	config, err := configs.LoadConfig()
	if err != nil {
		logrus.Fatal("Error loading config:", err.Error())
	}

	// Initialize database connection
	db, err := database.NewMySQLConnection(&config.MySQL)
	if err != nil {
		logrus.Fatal("Error connecting to MySQL:", err.Error())
	}

	println(db)

	cloudinaryUploader := cloudinary.NewClodinaryUploader(&config.Cloudinary)

	//Create an validator instance
	validate := validator.New()

	//Create an Openai instance
	openAi := openai.NewOpenAi(&config.OpenAI)

	jwt:= jwt.NewJwt(&config.Jwt)

	// Create an Midtrans Core Api instance
	// midtransCoreApi := midtrans.NewMidtransCoreApi(&config.Midtrans)


	// Create an Echo instance
	e := echo.New()


	internal.Setup(db, e, validate, openAi, cloudinaryUploader, jwt)

	// Serve static HTML file for the root path
	// e.GET("/", func(c echo.Context) error {
	// 	file, err := static.Content.ReadFile("index.html")
	// 	if err != nil {
	// 		return c.String(http.StatusInternalServerError, "Error reading HTML file")
	// 	}
	// 	return c.HTMLBlob(http.StatusOK, file)
	// })

	// Middleware and server configuration
	e.Pre(middleware.RemoveTrailingSlash())
	e.Use(middleware.CORS())
	e.Use(middleware.LoggerWithConfig(
		middleware.LoggerConfig{
			Format: "method=${method}, uri=${uri}, status=${status}, time=${time_rfc3339}\n",
		},
	))

	// Start the Echo server in a goroutine
	go func() {
		if err := e.Start(":8080"); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Error starting server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	// quit := make(chan os.Signal, 1)
	// signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	// <-quit

	// // Shutdown Echo gracefully
	// if err := e.Shutdown(context.Background()); err != nil {
	// 	logrus.Fatal("Error shutting down server:", err)
	// }

	logrus.Info("Server shut down gracefully")
}
