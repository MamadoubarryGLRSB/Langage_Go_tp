# Langage Go - TPs

Travaux pratiques du cours Go. Chaque exercice est dans son propre dossier avec son `go.mod`.

## Prérequis

- Go 1.18+ installé
- `curl` pour tester les APIs (ou Postman / Thunder Client)
- Pour l'exercice 5d : `sqlite3` en ligne de commande (optionnel)

---

## exercice-4a — Goroutines et synchronisation

```bash
cd exercice-4a
go run .
```

Le programme enchaîne les 4 exercices du TP (lancement simple, WaitGroup, canaux, pool de travailleurs). Tout s'affiche directement dans le terminal.

---

## exercice-5a — API REST avec net/http

**Terminal 1** — lancer le serveur :

```bash
cd exercice-5a
go run .
```

**Terminal 2** — tester :

```bash
# Lister les items
curl http://localhost:8080/items

# Récupérer un item
curl http://localhost:8080/items/1

# Créer un item
curl -X POST http://localhost:8080/items \
  -H "Content-Type: application/json" \
  -d '{"name":"Écran","description":"Moniteur 27 pouces"}'

# Modifier un item (remplacer 2 par l'ID voulu)
curl -X PUT http://localhost:8080/items/2 \
  -H "Content-Type: application/json" \
  -d '{"name":"Clavier Pro","description":"Mécanique"}'

# Supprimer un item
curl -X DELETE http://localhost:8080/items/3
```

Le serveur tourne sur le port **8080**. `Ctrl+C` pour l'arrêter.

---

## exercice-5b — API Todo avec Gin

**Terminal 1** :

```bash
cd exercice-5b
go run .
```

**Terminal 2** :

```bash
# GET — pas besoin de clé API
curl http://localhost:8081/tasks
curl http://localhost:8081/tasks/1

# POST / PUT / DELETE — header X-API-KEY obligatoire
curl -X POST http://localhost:8081/tasks \
  -H "Content-Type: application/json" \
  -H "X-API-KEY: super-secret-key" \
  -d '{"title":"Ma tâche","description":"À faire"}'

curl -X PUT http://localhost:8081/tasks/2 \
  -H "Content-Type: application/json" \
  -H "X-API-KEY: super-secret-key" \
  -d '{"done":true}'

curl -X DELETE http://localhost:8081/tasks/3 \
  -H "X-API-KEY: super-secret-key"
```

Port **8081** (pour pas entrer en conflit avec le 5a). Les logs des requêtes s'affichent dans le terminal du serveur.

---

## exercice-5c — Sérialisation JSON

```bash
cd exercice-5c
go run .
```

Pas de serveur ici : le programme affiche les résultats de chaque exercice (Marshal, Unmarshal, struct tags, gestion d'erreurs) directement dans la console.

---

## exercice-5d — Bases de données (sql, sqlx, GORM)

```bash
cd exercice-5d
go run .
```

Le programme crée deux fichiers SQLite (`test.db` et `gorm_test.db`), exécute les CRUD avec les trois approches, et affiche les résultats.

Pour vérifier le contenu des bases après exécution :

```bash
sqlite3 test.db "SELECT * FROM users;"
sqlite3 gorm_test.db "SELECT * FROM users;"
```

Les fichiers `.db` sont ignorés par git (voir `.gitignore`). Ils sont recréés à chaque `go run .`.

> Note : `go-sqlite3` utilise CGO. Si tu as une erreur de compilation, installe les outils Xcode : `xcode-select --install`

---

## Structure

```
exercice-4a/   Goroutines, WaitGroup, canaux
exercice-5a/   API REST net/http
exercice-5b/   API REST Gin + middlewares
exercice-5c/   JSON et struct tags
exercice-5d/   database/sql, sqlx, GORM
```
