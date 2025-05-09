package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	httpSwagger "github.com/swaggo/http-swagger"
	"log"
	"net/http"
	"os"
	"os/signal"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/client"
	_ "studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/docs"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/internal/controller"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/internal/repository"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/internal/service"
	"syscall"
	"time"
)

// @title Geo API
// @version 1.0
// @description API для поиска адресов и геокодирования.
// @host localhost:8080
// @BasePath /
func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Ошибка при загрузке .env файла")
	}

	// Чтение переменных из .env
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")

	// Формируем строку подключения
	connStr := fmt.Sprintf("user=%s password=%s dbname=%s host=%s port=%s sslmode=disable", dbUser, dbPassword, dbName, dbHost, dbPort)

	// Подключаемся к базе данных
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Ошибка при подключении к базе данных:", err)
	}
	defer db.Close()

	// Проверка подключения
	err = db.Ping()
	if err != nil {
		log.Fatal("Ошибка при проверке подключения:", err)
	} else {
		fmt.Println("Успешное подключение к базе данных!")
	}

	// Проверка существования таблицы
	_, err = db.ExecContext(context.Background(), `
    SELECT 1 FROM users LIMIT 1
`)
	if err != nil {
		log.Fatal("Ошибка при проверке таблицы users:", err)
	}

	userRepo := repository.NewPostgresUserRepository(db)
	userService := service.NewUserService(userRepo)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Реверс-прокси для других ресурсов
	proxy := NewReverseProxy("hugo", "1313")
	r.Group(func(r chi.Router) {
		r.Use(proxy.ReverseProxy)
	})

	responder := controller.JSONResponder{}
	factory := client.NewGeoClientFactory()
	geoClient, err := factory.CreateClient()
	if err != nil {
		log.Fatal("Ошибка подключения к RPC-серверу:", err)
	}
	log.Printf("Создан RPC клиент для протокола: %s", os.Getenv("RPC_PROTOCOL"))

	addressController := controller.NewAddressController(responder, geoClient)
	userController := controller.NewUserController(responder, userService)

	r.Get("/api", apiHandler)

	// Гео маршруты
	r.Route("/api/address", func(r chi.Router) {
		r.Post("/search", addressController.AddressSearchHandler)
		r.Post("/geocode", addressController.AddressGeocodeHandler)
	})

	// Пользовательские маршруты
	r.Route("/api/users", func(r chi.Router) {
		r.Post("/", userController.Create)
		r.Get("/", userController.List)
		r.Get("/{id}", userController.GetByID)
		r.Put("/", userController.Update)
		r.Delete("/{id}", userController.Delete)
	})

	// Настройка Swagger UI
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	// Создание HTTP-сервера
	server := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Создание канала для получения сигналов остановки
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		// Запуск сервера
		log.Printf("Running RPC server with protocol: %s\n", os.Getenv("RPC_PROTOCOL"))
		if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	// Ожидание сигнала остановки
	<-stop
	log.Println("Received shutdown signal, shutting down...")
	// Создание контекста с таймаутом для graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Остановка сервера с использованием graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Error during shutdown: %v", err)
	}

	log.Println("Server stopped gracefully")
}

// Маршрут для теста API
//
// @Summary Test endpoint
// @Description Returns a simple message
// @Accept  json
// @Produce  json
// @Success 200 {string} string "OK"
// @Router /api [get]
func apiHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from API"))
}
