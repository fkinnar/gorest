# Serveur REST Minimaliste en Go

Un exemple simple de serveur REST en Go avec SQLite.

## Structure du projet

- `main.go` - Point d'entrée du serveur
- `models/article.go` - Modèle de données Article
- `database/db.go` - Gestion de la base de données SQLite
- `handlers/handlers.go` - Handlers HTTP pour les endpoints REST
- `handlers/stats.go` - Handler asynchrone pour les statistiques

## Endpoints

- `GET /articles` - Liste tous les articles
- `GET /articles/:id` - Récupère un article par ID
- `POST /articles` - Crée un nouvel article
- `PUT /articles/:id` - Met à jour un article
- `DELETE /articles/:id` - Supprime un article
- `GET /stats` - Calcule des statistiques de manière asynchrone

## Installation

```bash
go mod download
go run main.go
```

Le serveur démarre sur `http://localhost:8080`
