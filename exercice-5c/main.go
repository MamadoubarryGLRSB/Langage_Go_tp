package main

import (
	"encoding/json"
	"fmt"
	"log"
)

// --- Exercice 1 : struct sans tags ---

type PersonneSimple struct {
	Nom   string
	Age   int
	Email string
	Actif bool
}

func exercice1() {
	fmt.Println("=== Exercice 1 : Sérialisation basique ===")

	p := PersonneSimple{
		Nom:   "Alice Dupont",
		Age:   30,
		Email: "alice.dupont@example.com",
		Actif: true,
	}

	data, err := json.Marshal(p)
	if err != nil {
		log.Fatalf("erreur Marshal exercice 1: %v", err)
	}

	fmt.Println("JSON:", string(data))
	fmt.Println()
	fmt.Println("Réponse : les clés JSON reprennent exactement les noms des champs Go")
	fmt.Println("(Nom, Age, Email, Actif) car sans struct tag, encoding/json utilise")
	fmt.Println("le nom du champ tel quel.")
	fmt.Println()
}

// --- Exercice 2 : struct tags ---

type Personne struct {
	Nom        string `json:"full_name"`
	Age        int    `json:"age_in_years"`
	Email      string `json:"contact_email,omitempty"`
	Actif      bool   `json:"is_active"`
	MotDePasse string `json:"-"`
}

func exercice2() {
	fmt.Println("=== Exercice 2 : Maîtrise des struct tags ===")

	p1 := Personne{
		Nom:        "Alice Dupont",
		Age:        30,
		Email:      "alice.dupont@example.com",
		Actif:      true,
		MotDePasse: "secret123",
	}

	p2 := Personne{
		Nom:        "Bob Martin",
		Age:        25,
		Email:      "",
		Actif:      false,
		MotDePasse: "autreSecret",
	}

	data1, err := json.Marshal(p1)
	if err != nil {
		log.Fatalf("erreur Marshal p1: %v", err)
	}
	data2, err := json.Marshal(p2)
	if err != nil {
		log.Fatalf("erreur Marshal p2: %v", err)
	}

	fmt.Println("Instance complète :", string(data1))
	fmt.Println("Instance email vide :", string(data2))
	fmt.Println()
	fmt.Println("Réponse omitempty : contact_email disparaît du JSON quand Email est \"\".")
	fmt.Println("Réponse MotDePasse : absent grâce au tag json:\"-\" qui ignore le champ.")
	fmt.Println()
}

// --- Exercice 3 : désérialisation ---

type Produit struct {
	ID      int     `json:"product_id"`
	Nom     string  `json:"item_name"`
	Prix    float64 `json:"unit_price"`
	EnStock bool    `json:"in_stock"`
}

func exercice3() {
	fmt.Println("=== Exercice 3 : Désérialisation ===")

	jsonString := `{
        "product_id": 101,
        "item_name": "Clavier Mécanique",
        "unit_price": 79.99,
        "in_stock": true
    }`

	var produit Produit
	if err := json.Unmarshal([]byte(jsonString), &produit); err != nil {
		log.Fatalf("erreur Unmarshal exercice 3: %v", err)
	}

	fmt.Printf("ID: %d\n", produit.ID)
	fmt.Printf("Nom: %s\n", produit.Nom)
	fmt.Printf("Prix: %.2f\n", produit.Prix)
	fmt.Printf("EnStock: %t\n", produit.EnStock)
	fmt.Println()
	fmt.Println("Réponse clé inconnue (description) : elle est simplement ignorée, pas d'erreur.")
	fmt.Println("Réponse unit_price en string : Unmarshal renvoie une erreur de type incompatible.")
	fmt.Println()
}

// --- Exercice 4 : gestion des erreurs ---

func exercice4() {
	fmt.Println("=== Exercice 4 : Gestion des erreurs ===")

	malformedJSON := `{
            "product_id": 102,
            "item_name": "Souris Gaming",
            "unit_price": 49.99,
            "in_stock": true,
        `

	wrongTypeJSON := `{
            "product_id": "103",
            "item_name": "Écran UltraWide",
            "unit_price": 399.99,
            "in_stock": true
        }`

	var p1, p2 Produit

	fmt.Println("JSON malformé :")
	if err := json.Unmarshal([]byte(malformedJSON), &p1); err != nil {
		fmt.Println("  Erreur:", err)
	} else {
		fmt.Println("  Pas d'erreur (inattendu)")
	}

	fmt.Println("JSON avec type incorrect :")
	if err := json.Unmarshal([]byte(wrongTypeJSON), &p2); err != nil {
		fmt.Println("  Erreur:", err)
	} else {
		fmt.Println("  Pas d'erreur (inattendu)")
	}

	fmt.Println()
	fmt.Println("Réponse : toujours vérifier l'erreur car Marshal/Unmarshal peuvent échouer")
	fmt.Println("(JSON invalide, types incompatibles, données trop volumineuses, etc.).")
	fmt.Println("Sans ce contrôle, on risque d'utiliser des données incorrectes ou vides.")
	fmt.Println()
}

// --- Exercice 5 : scénario Livre ---

type Livre struct {
	ID            int      `json:"book_id"`
	Titre         string   `json:"title"`
	Auteur        string   `json:"author_name"`
	Annee         int      `json:"publication_year"`
	Genres        []string `json:"genres,omitempty"`
	ISBN          string   `json:"isbn_code,omitempty"`
	EstDisponible bool     `json:"is_available"`
}

func exercice5() {
	fmt.Println("=== Exercice 5 : Scénario complet - Livre ===")

	livreComplet := Livre{
		ID:            1,
		Titre:         "Le Petit Prince",
		Auteur:        "Antoine de Saint-Exupéry",
		Annee:         1943,
		Genres:        []string{"Conte", "Jeunesse"},
		ISBN:          "978-2070612758",
		EstDisponible: true,
	}

	livrePartiel := Livre{
		ID:            2,
		Titre:         "1984",
		Auteur:        "George Orwell",
		Annee:         1949,
		Genres:        []string{},
		ISBN:          "",
		EstDisponible: false,
	}

	// Partie A : sérialisation
	jsonComplet, err := json.Marshal(livreComplet)
	if err != nil {
		log.Fatalf("erreur Marshal livre complet: %v", err)
	}
	jsonPartiel, err := json.Marshal(livrePartiel)
	if err != nil {
		log.Fatalf("erreur Marshal livre partiel: %v", err)
	}

	fmt.Println("Partie A - Livre complet :", string(jsonComplet))
	fmt.Println("Partie A - Livre partiel :", string(jsonPartiel))

	// Partie B : désérialisation
	var fromComplet Livre
	if err := json.Unmarshal(jsonComplet, &fromComplet); err != nil {
		log.Fatalf("erreur Unmarshal livre complet: %v", err)
	}
	fmt.Printf("Partie B - Depuis complet: %+v\n", fromComplet)

	var fromPartiel Livre
	if err := json.Unmarshal(jsonPartiel, &fromPartiel); err != nil {
		log.Fatalf("erreur Unmarshal livre partiel: %v", err)
	}
	fmt.Printf("Partie B - Depuis partiel: %+v\n", fromPartiel)

	fmt.Println()
	fmt.Println("--- Défi de réflexion ---")
	fmt.Println("Q1 - Objet imbriqué publisher_info :")
	fmt.Println(`  type Editeur struct {
      Nom      string ` + "`json:\"name\"`" + `
      Location string ` + "`json:\"location\"`" + `
  }
  type LivreAvecEditeur struct {
      ...
      Editeur Editeur ` + "`json:\"publisher_info\"`" + `
  }`)
	fmt.Println("Q2 - DateAjout en timestamp Unix : implémenter json.Marshaler et")
	fmt.Println("json.Unmarshaler sur un type personnalisé, ou utiliser un champ int64")
	fmt.Println("avec conversion manuelle depuis time.Time.")
	fmt.Println()
}

func main() {
	fmt.Println("TP : Sérialisation JSON en Go")
	fmt.Println()

	exercice1()
	exercice2()
	exercice3()
	exercice4()
	exercice5()
}
