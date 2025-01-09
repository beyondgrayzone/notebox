package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"notebox/wiki/internal/http"
	"notebox/wiki/internal/wiki"
)

func printUsage() {
	fmt.Println(`NoteBox – lightweight selfhosted wiki 

	Usage:
	notebox [--port <PORT>] [--storage <DIR>] [--admin-password <PASSWORD>]
	notebox reset-admin-password
	notebox --help

	Options:
	--port             Port to run the server on (default: 8080)
	--storage          Path to storage directory (default: ./data)
	--admin-password   Initial admin password (used only if no admin exists)
	--jwt-secret       Secret for signing auth tokens (JWT) (required)

	Environment variables:
	NOTEBOX_PORT
	NOTEBOX_STORAGE_DIR
	NOTEBOX_ADMIN_PASSWORD
	`)
}

func main() {

	// flags
	portFlag := flag.String("port", "", "port to run the server on")
	storageFlag := flag.String("storage", "", "path to storage directory")
	adminPasswordFlag := flag.String("admin-password", "", "initial admin password")
	jwtSecretFlag := flag.String("jwt-secret", "", "JWT secret for authentication")
	flag.Parse()

	port := getOrFallback(*portFlag, "NOTEBOX_PORT", "8080")
	storageDir := getOrFallback(*storageFlag, "NOTEBOX_STORAGE_DIR", "./data")
	adminPassword := getOrFallback(*adminPasswordFlag, "NOTEBOX_ADMIN_PASSWORD", "admin")
	jwtSecret := getOrFallback(*jwtSecretFlag, "NOTEBOX_JWT_SECRET", "")

	// Check if storage directory exists
	if _, err := os.Stat(storageDir); os.IsNotExist(err) {
		if err := os.MkdirAll(storageDir, 0755); err != nil {
			log.Fatalf("Failed to create storage directory: %v", err)
		}
	}

	args := flag.Args()
	if len(args) > 0 {
		switch args[0] {
		case "reset-admin-password":
			// Note: No JWT secret needed for this command
			w, err := wiki.NewWiki(storageDir, adminPassword, "")
			if err != nil {
				log.Fatalf("Failed to initialize Wiki: %v", err)
			}
			defer w.Close()
			user, err := w.ResetAdminUserPassword()
			if err != nil {
				log.Fatalf("Password reset failed: %v", err)
			}

			fmt.Println("Admin password reset successfully.")
			fmt.Printf("New password for user %s: %s\n", user.Username, user.Password)
			return
		case "--help", "-h", "help":
			printUsage()
			return
		default:
			fmt.Printf("Unknown command: %s\n\n", args[1])
			printUsage()
			return
		}
	}

	if jwtSecret == "" {
		log.Fatal("JWT secret is required. Set it using --jwt-secret or NOTEBOX_JWT_SECRET environment variable.")
	}

	// needs to get injected by environment variable later
	w, err := wiki.NewWiki(storageDir, adminPassword, jwtSecret)
	if err != nil {
		log.Fatalf("Failed to initialize Wiki: %v", err)
	}
	defer w.Close()

	router := http.NewRouter(w)

	// Start server
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getOrFallback(flagVal, envVar, def string) string {
	if flagVal != "" {
		return flagVal
	}
	if env := os.Getenv(envVar); env != "" {
		return env
	}
	return def
}
