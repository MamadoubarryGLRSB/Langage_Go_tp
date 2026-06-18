package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func dureeAleatoire() time.Duration {
	return time.Duration(50+rand.Intn(451)) * time.Millisecond
}

// Exercice 1 : pas de synchronisation
func effectuerTache(id int) {
	fmt.Printf("Goroutine %d: Debut de la tache...\n", id)
	time.Sleep(dureeAleatoire())
	fmt.Printf("Goroutine %d: Tache terminee.\n", id)
}

func exercice1() {
	fmt.Println("Exercice 1 - lancement sans synchronisation")

	for i := 1; i <= 5; i++ {
		go effectuerTache(i)
	}

	fmt.Println("Toutes les goroutines lancees.")
	fmt.Println("Le main se termine tout de suite : certaines goroutines peuvent ne pas finir.")
	fmt.Println("Pourquoi : quand main retourne, le programme s'arrete et tue les goroutines restantes.")

	// pause pour la demo enchainee (en vrai, on ne fait pas ca)
	time.Sleep(600 * time.Millisecond)
	fmt.Println()
}

// Exercice 2 : WaitGroup
func effectuerTacheWG(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Goroutine %d: Debut de la tache...\n", id)
	time.Sleep(dureeAleatoire())
	fmt.Printf("Goroutine %d: Tache terminee.\n", id)
}

func exercice2() {
	fmt.Println("Exercice 2 - synchronisation avec WaitGroup")

	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go effectuerTacheWG(i, &wg)
	}

	fmt.Println("Toutes les goroutines lancees.")
	wg.Wait()
	fmt.Println("Toutes les goroutines ont termine leur execution.")
	fmt.Println("WaitGroup bloque main jusqu'a ce que chaque goroutine appelle Done().")
	fmt.Println()
}

// Exercice 3 : WaitGroup + canal
func effectuerTacheCanal(id int, resultChan chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Goroutine %d: Debut de la tache...\n", id)
	time.Sleep(dureeAleatoire())
	resultChan <- fmt.Sprintf("Goroutine %d a termine avec succes.", id)
	fmt.Printf("Goroutine %d: Tache terminee.\n", id)
}

func exercice3() {
	fmt.Println("Exercice 3 - recuperation des resultats avec un canal")

	var wg sync.WaitGroup
	resultChan := make(chan string, 5) // bufferise pour eviter un blocage a l'envoi

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go effectuerTacheCanal(i, resultChan, &wg)
	}

	wg.Wait()
	close(resultChan)

	fmt.Println("Messages recus depuis le canal :")
	for msg := range resultChan {
		fmt.Println(" ", msg)
	}

	fmt.Println("L'ordre des resultats ne suit pas forcement les IDs : les goroutines finissent")
	fmt.Println("a des moments differents selon le temps de sleep aleatoire.")
	fmt.Println()
}

// Exercice 4 : pool de travailleurs
func travailleur(id int, taches <-chan int, resultats chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for tacheID := range taches {
		fmt.Printf("Travailleur %d traite la tache %d...\n", id, tacheID)
		time.Sleep(dureeAleatoire())
		resultats <- fmt.Sprintf("Travailleur %d a fini la tache %d", id, tacheID)
	}
	fmt.Printf("Travailleur %d: plus de taches, arret.\n", id)
}

func exercice4() {
	fmt.Println("Exercice 4 - pool de travailleurs")

	const nbTravailleurs = 3
	const nbTaches = 10

	var wg sync.WaitGroup
	taches := make(chan int)
	resultats := make(chan string, nbTaches)

	for i := 1; i <= nbTravailleurs; i++ {
		wg.Add(1)
		go travailleur(i, taches, resultats, &wg)
	}

	go func() {
		for t := 1; t <= nbTaches; t++ {
			taches <- t
		}
		close(taches)
	}()

	wg.Wait()
	close(resultats)

	fmt.Println("Resultats :")
	for r := range resultats {
		fmt.Println(" ", r)
	}

	fmt.Println("Avec 3 travailleurs, plusieurs taches sont traitees en parallele.")
	fmt.Println("Plus de travailleurs = souvent plus rapide, jusqu'a un certain point.")
	fmt.Println()
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("TP : Goroutines et synchronisation")
	fmt.Println()

	exercice1()
	exercice2()
	exercice3()
	exercice4()
}
