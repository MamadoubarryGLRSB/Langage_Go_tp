package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// User représente un utilisateur dans la base de données.
type User struct {
	ID    int    `db:"id" gorm:"primaryKey;autoIncrement"`
	Name  string `db:"name"`
	Email string `db:"email"`
}

// createTableSQL crée la table users pour database/sql et sqlx.
func createTableSQL(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT UNIQUE NOT NULL
		)
	`)
	return err
}

// --- Exercice 1.2 : CRUD avec database/sql ---

func CreateUserSQL(db *sql.DB, user User) (int64, error) {
	result, err := db.Exec(
		"INSERT INTO users (name, email) VALUES (?, ?)",
		user.Name, user.Email,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetUsersSQL(db *sql.DB) ([]User, error) {
	rows, err := db.Query("SELECT id, name, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func GetUserByIDSQL(db *sql.DB, id int) (*User, error) {
	var u User
	err := db.QueryRow(
		"SELECT id, name, email FROM users WHERE id = ?",
		id,
	).Scan(&u.ID, &u.Name, &u.Email)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func UpdateUserSQL(db *sql.DB, user User) error {
	_, err := db.Exec(
		"UPDATE users SET name = ?, email = ? WHERE id = ?",
		user.Name, user.Email, user.ID,
	)
	return err
}

func DeleteUserSQL(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

// --- Exercice 1.3 : CRUD avec sqlx ---

func CreateUserSQLX(db *sqlx.DB, user User) (int64, error) {
	result, err := db.Exec(
		"INSERT INTO users (name, email) VALUES (?, ?)",
		user.Name, user.Email,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetUsersSQLX(db *sqlx.DB) ([]User, error) {
	var users []User
	err := db.Select(&users, "SELECT id, name, email FROM users")
	return users, err
}

func GetUserByIDSQLX(db *sqlx.DB, id int) (*User, error) {
	var u User
	err := db.Get(&u, "SELECT id, name, email FROM users WHERE id = ?", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func UpdateUserSQLX(db *sqlx.DB, user User) error {
	_, err := db.Exec(
		"UPDATE users SET name = ?, email = ? WHERE id = ?",
		user.Name, user.Email, user.ID,
	)
	return err
}

func DeleteUserSQLX(db *sqlx.DB, id int) error {
	_, err := db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

// --- Exercice 2.2 : CRUD avec GORM ---

func CreateUserGORM(db *gorm.DB, user User) error {
	return db.Create(&user).Error
}

func GetUsersGORM(db *gorm.DB) ([]User, error) {
	var users []User
	err := db.Find(&users).Error
	return users, err
}

func GetUserByIDGORM(db *gorm.DB, id int) (*User, error) {
	var u User
	err := db.First(&u, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func UpdateUserGORM(db *gorm.DB, user User) error {
	return db.Model(&User{}).Where("id = ?", user.ID).Updates(map[string]interface{}{
		"name":  user.Name,
		"email": user.Email,
	}).Error
}

func DeleteUserGORM(db *gorm.DB, id int) error {
	return db.Delete(&User{}, id).Error
}

func printUsers(title string, users []User) {
	fmt.Println(title)
	if len(users) == 0 {
		fmt.Println("  (aucun utilisateur)")
		return
	}
	for _, u := range users {
		fmt.Printf("  ID=%d | Name=%s | Email=%s\n", u.ID, u.Name, u.Email)
	}
}

func testSQL(db *sql.DB) {
	fmt.Println("=== Exercice 1.2 : database/sql ===")

	id1, err := CreateUserSQL(db, User{Name: "Alice", Email: "alice@example.com"})
	if err != nil {
		log.Fatalf("CreateUserSQL: %v", err)
	}
	fmt.Printf("Créé Alice, ID=%d\n", id1)

	id2, err := CreateUserSQL(db, User{Name: "Bob", Email: "bob@example.com"})
	if err != nil {
		log.Fatalf("CreateUserSQL Bob: %v", err)
	}
	fmt.Printf("Créé Bob, ID=%d\n", id2)

	users, err := GetUsersSQL(db)
	if err != nil {
		log.Fatalf("GetUsersSQL: %v", err)
	}
	printUsers("Tous les utilisateurs :", users)

	user, err := GetUserByIDSQL(db, int(id1))
	if err != nil {
		log.Fatalf("GetUserByIDSQL: %v", err)
	}
	fmt.Printf("GetUserByIDSQL(%d): %+v\n", id1, user)

	if err := UpdateUserSQL(db, User{ID: int(id1), Name: "Alice Martin", Email: "alice.martin@example.com"}); err != nil {
		log.Fatalf("UpdateUserSQL: %v", err)
	}
	fmt.Println("Alice mise à jour")

	if err := DeleteUserSQL(db, int(id2)); err != nil {
		log.Fatalf("DeleteUserSQL: %v", err)
	}
	fmt.Printf("Bob (ID=%d) supprimé\n", id2)

	users, err = GetUsersSQL(db)
	if err != nil {
		log.Fatalf("GetUsersSQL final: %v", err)
	}
	printUsers("Après mise à jour et suppression :", users)
	fmt.Println()
}

func testSQLX(db *sqlx.DB) {
	fmt.Println("=== Exercice 1.3 : sqlx ===")
	fmt.Println("sqlx simplifie le mapping : Select() et Get() remplissent directement les structs.")

	// On repart sur une table vide pour montrer sqlx clairement.
	if _, err := db.Exec("DELETE FROM users"); err != nil {
		log.Fatalf("reset sqlx: %v", err)
	}

	id1, err := CreateUserSQLX(db, User{Name: "Charlie", Email: "charlie@example.com"})
	if err != nil {
		log.Fatalf("CreateUserSQLX: %v", err)
	}
	fmt.Printf("Créé Charlie, ID=%d\n", id1)

	id2, err := CreateUserSQLX(db, User{Name: "Diana", Email: "diana@example.com"})
	if err != nil {
		log.Fatalf("CreateUserSQLX Diana: %v", err)
	}
	fmt.Printf("Créé Diana, ID=%d\n", id2)

	users, err := GetUsersSQLX(db)
	if err != nil {
		log.Fatalf("GetUsersSQLX: %v", err)
	}
	printUsers("Tous les utilisateurs (sqlx.Select) :", users)

	user, err := GetUserByIDSQLX(db, int(id2))
	if err != nil {
		log.Fatalf("GetUserByIDSQLX: %v", err)
	}
	fmt.Printf("GetUserByIDSQLX(%d): %+v\n", id2, user)

	if err := UpdateUserSQLX(db, User{ID: int(id2), Name: "Diana Prince", Email: "diana.prince@example.com"}); err != nil {
		log.Fatalf("UpdateUserSQLX: %v", err)
	}
	fmt.Println("Diana mise à jour")

	if err := DeleteUserSQLX(db, int(id1)); err != nil {
		log.Fatalf("DeleteUserSQLX: %v", err)
	}
	fmt.Printf("Charlie (ID=%d) supprimé\n", id1)

	users, err = GetUsersSQLX(db)
	if err != nil {
		log.Fatalf("GetUsersSQLX final: %v", err)
	}
	printUsers("Après mise à jour et suppression :", users)
	fmt.Println()
}

func testGORM(gormDB *gorm.DB) {
	fmt.Println("=== Exercice 2 : GORM ===")

	if err := CreateUserGORM(gormDB, User{Name: "Eve", Email: "eve@example.com"}); err != nil {
		log.Fatalf("CreateUserGORM Eve: %v", err)
	}
	if err := CreateUserGORM(gormDB, User{Name: "Frank", Email: "frank@example.com"}); err != nil {
		log.Fatalf("CreateUserGORM Frank: %v", err)
	}

	all, err := GetUsersGORM(gormDB)
	if err != nil {
		log.Fatalf("GetUsersGORM après création: %v", err)
	}
	var eveID, frankID int
	for _, u := range all {
		switch u.Email {
		case "eve@example.com":
			eveID = u.ID
		case "frank@example.com":
			frankID = u.ID
		}
	}
	fmt.Printf("Créé Eve, ID auto=%d\n", eveID)
	fmt.Printf("Créé Frank, ID auto=%d\n", frankID)

	users, err := GetUsersGORM(gormDB)
	if err != nil {
		log.Fatalf("GetUsersGORM: %v", err)
	}
	printUsers("Tous les utilisateurs (GORM Find) :", users)

	user, err := GetUserByIDGORM(gormDB, eveID)
	if err != nil {
		log.Fatalf("GetUserByIDGORM: %v", err)
	}
	fmt.Printf("GetUserByIDGORM(%d): %+v\n", eveID, user)

	if err := UpdateUserGORM(gormDB, User{ID: eveID, Name: "Eve Dupont", Email: "eve.dupont@example.com"}); err != nil {
		log.Fatalf("UpdateUserGORM: %v", err)
	}
	fmt.Println("Eve mise à jour")

	if err := DeleteUserGORM(gormDB, frankID); err != nil {
		log.Fatalf("DeleteUserGORM: %v", err)
	}
	fmt.Printf("Frank (ID=%d) supprimé\n", frankID)

	users, err = GetUsersGORM(gormDB)
	if err != nil {
		log.Fatalf("GetUsersGORM final: %v", err)
	}
	printUsers("Après mise à jour et suppression :", users)
	fmt.Println()
}

func main() {
	// Suppression des anciennes bases pour repartir proprement à chaque exécution.
	_ = os.Remove("test.db")
	_ = os.Remove("gorm_test.db")

	fmt.Println("TP : Accès aux bases de données en Go")
	fmt.Println()

	// --- Partie 1 : database/sql + sqlx sur test.db ---
	db, err := sql.Open("sqlite3", "./test.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}
	log.Println("Connecté à la base de données SQLite (database/sql).")

	if err := createTableSQL(db); err != nil {
		log.Fatalf("création table: %v", err)
	}
	log.Println("Table users créée.")

	testSQL(db)

	sqlxDB := sqlx.NewDb(db, "sqlite3")
	testSQLX(sqlxDB)

	// --- Partie 2 : GORM sur gorm_test.db ---
	gormDB, err := gorm.Open(sqlite.Open("gorm_test.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Échec de la connexion à la base de données GORM:", err)
	}
	log.Println("Connecté à la base de données SQLite avec GORM.")

	if err := gormDB.AutoMigrate(&User{}); err != nil {
		log.Fatal("Échec de l'auto-migration GORM:", err)
	}
	log.Println("Auto-migration GORM effectuée.")

	testGORM(gormDB)

	fmt.Println("=== Comparaison rapide ===")
	fmt.Println("database/sql : contrôle total, plus verbeux (Scan manuel).")
	fmt.Println("sqlx         : même SQL, mapping struct automatique (Select/Get).")
	fmt.Println("GORM         : ORM, migrations auto, code CRUD très concis.")
}
