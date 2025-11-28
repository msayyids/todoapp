package main

import (
	"fmt"
	"log"
	"net/http"
	"todoapp/middleware"
	"todoapp/router"
)

func main() {
	apps := router.InitRoutes()

	port := 8080

	handler := middleware.CORS(apps)

	serverAddress := fmt.Sprintf(":%d", port)
	log.Printf("server is running on %s", serverAddress)
	if err := http.ListenAndServe(serverAddress, handler); err != nil {
		log.Panic(err)
	}
}
