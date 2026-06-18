package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// Item représente un élément de notre collection en mémoire.
type Item struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Stockage en mémoire : pas de base de données pour ce TP.
var items = []Item{
	{ID: "1", Name: "Ordinateur", Description: "Laptop pour le développement"},
	{ID: "2", Name: "Clavier", Description: "Clavier mécanique RGB"},
	{ID: "3", Name: "Souris", Description: "Souris sans fil ergonomique"},
}

// writeJSON envoie une réponse JSON avec le bon Content-Type et le code HTTP voulu.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			log.Printf("erreur encodage JSON: %v", err)
		}
	}
}

// writeError renvoie un message d'erreur simple au format JSON.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// methodNotAllowed répond quand la méthode HTTP n'est pas celle attendue.
func methodNotAllowed(w http.ResponseWriter, method string) {
	writeError(w, http.StatusMethodNotAllowed, fmt.Sprintf("méthode %s non autorisée", method))
}

// extractItemID récupère l'ID depuis un chemin du type /items/{id}.
func extractItemID(path string) (string, bool) {
	id := strings.TrimPrefix(path, "/items/")
	if id == "" || id == path || strings.Contains(id, "/") {
		return "", false
	}
	return id, true
}

// findItemIndex cherche un élément par son ID et retourne son index dans le slice.
func findItemIndex(id string) (int, bool) {
	for i, item := range items {
		if item.ID == id {
			return i, true
		}
	}
	return -1, false
}

// getItemsHandler : GET /items — liste tous les éléments.
func getItemsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, r.Method)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// getItemHandler : GET /items/{id} — récupère un élément par son ID.
func getItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, r.Method)
		return
	}

	id, ok := extractItemID(r.URL.Path)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID invalide dans l'URL")
		return
	}

	index, found := findItemIndex(id)
	if !found {
		writeError(w, http.StatusNotFound, "élément introuvable")
		return
	}

	writeJSON(w, http.StatusOK, items[index])
}

// createItemHandler : POST /items — ajoute un nouvel élément.
func createItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, r.Method)
		return
	}

	var newItem Item
	if err := json.NewDecoder(r.Body).Decode(&newItem); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return
	}

	if strings.TrimSpace(newItem.Name) == "" {
		writeError(w, http.StatusBadRequest, "le champ name est obligatoire")
		return
	}

	// L'ID est généré côté serveur pour garantir l'unicité.
	newItem.ID = uuid.New().String()
	items = append(items, newItem)

	writeJSON(w, http.StatusCreated, newItem)
}

// updateItemHandler : PUT /items/{id} — met à jour un élément existant.
func updateItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		methodNotAllowed(w, r.Method)
		return
	}

	id, ok := extractItemID(r.URL.Path)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID invalide dans l'URL")
		return
	}

	var updated Item
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide")
		return
	}

	index, found := findItemIndex(id)
	if !found {
		writeError(w, http.StatusNotFound, "élément introuvable")
		return
	}

	// On ne modifie que le nom et la description, l'ID reste celui de l'URL.
	items[index].Name = updated.Name
	items[index].Description = updated.Description

	writeJSON(w, http.StatusOK, items[index])
}

// deleteItemHandler : DELETE /items/{id} — supprime un élément.
func deleteItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		methodNotAllowed(w, r.Method)
		return
	}

	id, ok := extractItemID(r.URL.Path)
	if !ok {
		writeError(w, http.StatusBadRequest, "ID invalide dans l'URL")
		return
	}

	index, found := findItemIndex(id)
	if !found {
		writeError(w, http.StatusNotFound, "élément introuvable")
		return
	}

	// Suppression classique d'un élément dans un slice Go.
	items = append(items[:index], items[index+1:]...)
	w.WriteHeader(http.StatusNoContent)
}

// itemsHandler route /items (liste + création).
func itemsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getItemsHandler(w, r)
	case http.MethodPost:
		createItemHandler(w, r)
	default:
		methodNotAllowed(w, r.Method)
	}
}

// itemByIDHandler route /items/{id} (lecture, mise à jour, suppression).
func itemByIDHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getItemHandler(w, r)
	case http.MethodPut:
		updateItemHandler(w, r)
	case http.MethodDelete:
		deleteItemHandler(w, r)
	default:
		methodNotAllowed(w, r.Method)
	}
}

func main() {
	mux := http.NewServeMux()

	// /items gère GET (tous) et POST (création).
	mux.HandleFunc("/items", itemsHandler)
	// /items/ gère GET, PUT et DELETE sur un ID précis.
	mux.HandleFunc("/items/", itemByIDHandler)

	addr := ":8080"
	fmt.Printf("Serveur API démarré sur http://localhost%s\n", addr)
	fmt.Println("Endpoints disponibles :")
	fmt.Println("  GET    /items")
	fmt.Println("  GET    /items/{id}")
	fmt.Println("  POST   /items")
	fmt.Println("  PUT    /items/{id}")
	fmt.Println("  DELETE /items/{id}")

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("impossible de démarrer le serveur: %v", err)
	}
}
