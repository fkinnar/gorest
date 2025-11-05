package handlers

import (
	"encoding/json"
	"gorest/database"
	"gorest/models"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// GetArticles récupère tous les articles
func GetArticles(w http.ResponseWriter, r *http.Request) {
	articles, err := database.GetAllArticles()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(articles)
}

// GetArticle récupère un article par ID
func GetArticle(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "ID invalide", http.StatusBadRequest)
		return
	}

	article, err := database.GetArticleByID(id)
	if err != nil {
		http.Error(w, "Article non trouvé", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(article)
}

// CreateArticle crée un nouvel article
func CreateArticle(w http.ResponseWriter, r *http.Request) {
	var req models.CreateArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Données invalides", http.StatusBadRequest)
		return
	}

	// Validation simple
	if req.Titre == "" || req.Contenu == "" || req.Auteur == "" {
		http.Error(w, "Titre, contenu et auteur sont requis", http.StatusBadRequest)
		return
	}

	article, err := database.CreateArticle(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(article)
}

// UpdateArticle met à jour un article existant
func UpdateArticle(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "ID invalide", http.StatusBadRequest)
		return
	}

	var req models.UpdateArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Données invalides", http.StatusBadRequest)
		return
	}

	article, err := database.UpdateArticle(id, req)
	if err != nil {
		http.Error(w, "Article non trouvé ou erreur de mise à jour", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(article)
}

// DeleteArticle supprime un article
func DeleteArticle(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "ID invalide", http.StatusBadRequest)
		return
	}

	if err := database.DeleteArticle(id); err != nil {
		http.Error(w, "Article non trouvé ou erreur de suppression", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// SetupRoutes configure toutes les routes
func SetupRoutes() *mux.Router {
	router := mux.NewRouter()

	router.HandleFunc("/articles", GetArticles).Methods("GET")
	router.HandleFunc("/articles/{id}", GetArticle).Methods("GET")
	router.HandleFunc("/articles", CreateArticle).Methods("POST")
	router.HandleFunc("/articles/{id}", UpdateArticle).Methods("PUT")
	router.HandleFunc("/articles/{id}", DeleteArticle).Methods("DELETE")
	router.HandleFunc("/stats", GetStats).Methods("GET")

	return router
}
