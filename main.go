package main

import (
	"fmt"
	"gorest/database"
	"gorest/handlers"
	"log"
	"net/http"
)

func main() {
	// Initialiser la base de données
	if err := database.InitDB(); err != nil {
		log.Fatal("Erreur lors de l'initialisation de la base de données:", err)
	}
	fmt.Println("✓ Base de données initialisée")

	// Configurer les routes
	router := handlers.SetupRoutes()
	fmt.Println("✓ Routes configurées")

	// Démarrer le serveur
	port := ":8080"
	fmt.Printf("✓ Serveur REST démarré sur http://localhost%s\n", port)
	fmt.Println("\nEndpoints disponibles:")
	fmt.Println("  GET    /articles      - Liste tous les articles")
	fmt.Println("  GET    /articles/:id  - Récupère un article")
	fmt.Println("  POST   /articles      - Crée un nouvel article")
	fmt.Println("  PUT    /articles/:id  - Met à jour un article")
	fmt.Println("  DELETE /articles/:id  - Supprime un article")
	fmt.Println("  GET    /stats         - Statistiques (asynchrone)")
	fmt.Println()

	if err := http.ListenAndServe(port, router); err != nil {
		log.Fatal("Erreur serveur:", err)
	}
}
