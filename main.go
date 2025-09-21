package main

import (
	"goitech/config"
	"goitech/limiter"
	"goitech/middleware"
	"goitech/routes"
	"log"
	"net/http"
	"time"

	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

func main() {
	_ = godotenv.Load()
	config.InitSession()
	config.InitDB()
	config.InitRedis()
	r := routes.RegisterRoutes()

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"}, // atau "*"
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "multipart/form-data"},
		AllowCredentials: true,
	})

	var handler http.Handler = r
	handler = c.Handler(handler)
	handler = config.SessionManager.LoadAndSave(handler)

	{
		lb := limiter.NewTokenBucketLimiter(config.Redis, limiter.TokenBucketConfig{Capacity: 100, RefillRate: 50, Prefix: "rl", TTL: 2 * time.Hour})
		handler = middleware.RateLimit(middleware.RateLimitOptions{Limiter: lb, Key: middleware.KeyByIP(), PolicyName: "token-bucket; cap=100; refill=50/s", Limit: 100})(handler)
	}
	log.Fatal(http.ListenAndServe(":8080", handler))

}
