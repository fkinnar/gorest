package models

import "time"

// Article représente un article dans notre système
type Article struct {
	ID        int       `json:"id"`
	Titre     string    `json:"titre"`
	Contenu   string    `json:"contenu"`
	Auteur    string    `json:"auteur"`
	DateCree  time.Time `json:"date_cree"`
	DateModif time.Time `json:"date_modif"`
}

// CreateArticleRequest représente les données pour créer un article
type CreateArticleRequest struct {
	Titre   string `json:"titre"`
	Contenu string `json:"contenu"`
	Auteur  string `json:"auteur"`
}

// UpdateArticleRequest représente les données pour mettre à jour un article
type UpdateArticleRequest struct {
	Titre   string `json:"titre"`
	Contenu string `json:"contenu"`
	Auteur  string `json:"auteur"`
}
