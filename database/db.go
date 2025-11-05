package database

import (
	"database/sql"
	"gorest/models"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// InitDB initialise la connexion à la base de données SQLite
func InitDB() error {
	var err error
	DB, err = sql.Open("sqlite3", "./articles.db")
	if err != nil {
		return err
	}

	// Créer la table articles si elle n'existe pas
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS articles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		titre TEXT NOT NULL,
		contenu TEXT NOT NULL,
		auteur TEXT NOT NULL,
		date_cree DATETIME NOT NULL,
		date_modif DATETIME NOT NULL
	);`

	_, err = DB.Exec(createTableQuery)
	return err
}

// GetAllArticles récupère tous les articles
func GetAllArticles() ([]models.Article, error) {
	rows, err := DB.Query("SELECT id, titre, contenu, auteur, date_cree, date_modif FROM articles ORDER BY date_cree DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var a models.Article
		err := rows.Scan(&a.ID, &a.Titre, &a.Contenu, &a.Auteur, &a.DateCree, &a.DateModif)
		if err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, nil
}

// GetArticleByID récupère un article par son ID
func GetArticleByID(id int) (*models.Article, error) {
	var a models.Article
	err := DB.QueryRow(
		"SELECT id, titre, contenu, auteur, date_cree, date_modif FROM articles WHERE id = ?",
		id,
	).Scan(&a.ID, &a.Titre, &a.Contenu, &a.Auteur, &a.DateCree, &a.DateModif)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// CreateArticle crée un nouvel article
func CreateArticle(req models.CreateArticleRequest) (*models.Article, error) {
	now := time.Now()
	result, err := DB.Exec(
		"INSERT INTO articles (titre, contenu, auteur, date_cree, date_modif) VALUES (?, ?, ?, ?, ?)",
		req.Titre, req.Contenu, req.Auteur, now, now,
	)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return GetArticleByID(int(id))
}

// UpdateArticle met à jour un article existant
func UpdateArticle(id int, req models.UpdateArticleRequest) (*models.Article, error) {
	_, err := DB.Exec(
		"UPDATE articles SET titre = ?, contenu = ?, auteur = ?, date_modif = ? WHERE id = ?",
		req.Titre, req.Contenu, req.Auteur, time.Now(), id,
	)
	if err != nil {
		return nil, err
	}

	return GetArticleByID(id)
}

// DeleteArticle supprime un article
func DeleteArticle(id int) error {
	_, err := DB.Exec("DELETE FROM articles WHERE id = ?", id)
	return err
}

// GetArticleCount retourne le nombre total d'articles
func GetArticleCount() (int, error) {
	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM articles").Scan(&count)
	return count, err
}

// GetAllArticlesContent récupère tous les contenus pour les statistiques
func GetAllArticlesContent() ([]string, error) {
	rows, err := DB.Query("SELECT contenu FROM articles")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contents []string
	for rows.Next() {
		var content string
		if err := rows.Scan(&content); err != nil {
			return nil, err
		}
		contents = append(contents, content)
	}
	return contents, nil
}
