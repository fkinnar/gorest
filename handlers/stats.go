package handlers

import (
	"encoding/json"
	"gorest/database"
	"net/http"
	"strings"
	"time"
)

// Stats représente les statistiques calculées
type Stats struct {
	NombreArticles     int     `json:"nombre_articles"`
	MoyenneMots        float64 `json:"moyenne_mots"`
	MoyenneCaracteres  float64 `json:"moyenne_caracteres"`
	ArticleLePlusLong  int     `json:"article_le_plus_long"`
	ArticleLePlusCourt int     `json:"article_le_plus_court"`
	TempsCalcul        string  `json:"temps_calcul"`
}

// GetStats calcule des statistiques de manière asynchrone
// Cet endpoint simule un calcul long qui pourrait prendre du temps
func GetStats(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	// Récupérer tous les contenus des articles
	contents, err := database.GetAllArticlesContent()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Effectuer le calcul de manière asynchrone dans une goroutine
	// Pour cet exemple, on simule un calcul un peu long
	statsChan := make(chan Stats, 1)

	go func() {
		// Simuler un traitement qui prend du temps
		// (par exemple, analyser chaque article)
		time.Sleep(500 * time.Millisecond) // Simulation d'un calcul

		stats := calculateStats(contents)
		elapsed := time.Since(startTime)
		stats.TempsCalcul = elapsed.String()
		statsChan <- stats
	}()

	// Attendre le résultat (avec timeout de sécurité)
	select {
	case stats := <-statsChan:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats)
	case <-time.After(5 * time.Second):
		http.Error(w, "Timeout lors du calcul des statistiques", http.StatusRequestTimeout)
		return
	}
}

// calculateStats effectue les calculs statistiques
func calculateStats(contents []string) Stats {
	if len(contents) == 0 {
		return Stats{
			NombreArticles: 0,
		}
	}

	var totalMots int
	var totalCaracteres int
	var maxMots int
	var minMots int = -1

	for _, content := range contents {
		// Compter les mots (séparés par des espaces)
		mots := strings.Fields(content)
		nombreMots := len(mots)
		nombreCaracteres := len(content)

		totalMots += nombreMots
		totalCaracteres += nombreCaracteres

		if nombreMots > maxMots {
			maxMots = nombreMots
		}
		if minMots == -1 || nombreMots < minMots {
			minMots = nombreMots
		}
	}

	nombreArticles := len(contents)
	moyenneMots := float64(totalMots) / float64(nombreArticles)
	moyenneCaracteres := float64(totalCaracteres) / float64(nombreArticles)

	return Stats{
		NombreArticles:     nombreArticles,
		MoyenneMots:        moyenneMots,
		MoyenneCaracteres:  moyenneCaracteres,
		ArticleLePlusLong:  maxMots,
		ArticleLePlusCourt: minMots,
	}
}
