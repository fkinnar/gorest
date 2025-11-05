# Exemples d'utilisation de l'API

## Installation et démarrage

```bash
# Télécharger les dépendances
go mod download

# Démarrer le serveur
go run main.go
```

## Exemples de requêtes

### 1. Créer un article (POST)

```bash
curl -X POST http://localhost:8080/articles \
  -H "Content-Type: application/json" \
  -d '{
    "titre": "Mon premier article",
    "contenu": "Ceci est le contenu de mon premier article. Il contient plusieurs mots pour tester les statistiques.",
    "auteur": "Jean Dupont"
  }'
```

### 2. Lister tous les articles (GET)

```bash
curl http://localhost:8080/articles
```

### 3. Récupérer un article par ID (GET)

```bash
curl http://localhost:8080/articles/1
```

### 4. Mettre à jour un article (PUT)

```bash
curl -X PUT http://localhost:8080/articles/1 \
  -H "Content-Type: application/json" \
  -d '{
    "titre": "Article modifié",
    "contenu": "Contenu mis à jour avec plus de texte pour tester les statistiques de manière plus réaliste.",
    "auteur": "Jean Dupont"
  }'
```

### 5. Supprimer un article (DELETE)

```bash
curl -X DELETE http://localhost:8080/articles/1
```

### 6. Obtenir les statistiques (GET - asynchrone)

```bash
curl http://localhost:8080/stats
```

Réponse exemple :

```json
{
  "nombre_articles": 3,
  "moyenne_mots": 15.5,
  "moyenne_caracteres": 89.2,
  "article_le_plus_long": 25,
  "article_le_plus_court": 8,
  "temps_calcul": "502ms"
}
```

## Exemple avec PowerShell (Windows)

```powershell
# Créer un article
Invoke-RestMethod -Uri "http://localhost:8080/articles" `
  -Method POST `
  -ContentType "application/json" `
  -Body '{"titre":"Article PowerShell","contenu":"Contenu test","auteur":"Test"}'

# Lister les articles
Invoke-RestMethod -Uri "http://localhost:8080/articles"

# Statistiques
Invoke-RestMethod -Uri "http://localhost:8080/stats"
```
