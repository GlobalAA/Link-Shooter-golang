package main

import (
	"GlobalAA/test/internal/app"
	"GlobalAA/test/internal/config"
	"GlobalAA/test/internal/mongo"
	"GlobalAA/test/internal/scheduler"
	"log"
	"sync"
)

// @title        URL Shortener API
// @version      1.0
// @description  Простой сервис для сокращения URL
// @host         localhost:8080
// @BasePath     /
func main() {
	cfg, err := config.Load()

	if err != nil {
		panic(err)
	}

	db := mongo.DB{}

	if err := db.Connect(&cfg.MongoDB); err != nil {
		panic(err)
	}
	defer db.Disconnect()

	fiber := app.New(&cfg, &db)

	scheduler := scheduler.New(&db)

	err = scheduler.InitJobs()

	if err != nil {
		log.Fatal(err)
	}

	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		log.Fatal(fiber.Listen(":8080"))
		defer wg.Done()
	}()

	go func() {
		scheduler.Run()
		defer wg.Done()
	}()

	wg.Wait()
}
