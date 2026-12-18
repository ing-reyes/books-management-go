package main

import (
	"books/internal/service"
	"books/internal/store"
	"books/internal/transport"
	"database/sql"

	_ "github.com/mattn/go-sqlite3"

	"fmt"
	"log"
	"net/http"
)

func main() {
	// Conectar a SQLite
	db, err := sql.Open("sqlite3", "./books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Crear el table ni no existe
	q := `
	CREATE TABLE IF NOT EXISTS books(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		author TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS users(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL
	);
	`
	if _, err := db.Exec(q); err != nil {
		log.Fatal(err.Error())
	}

	// Inyectar nuestras dependencias
	bookStore := store.New(db)
	bookService := service.New(bookStore)
	bookHandler := transport.New(bookService)

	userStore := store.NewUser(db)
	userService := service.NewUserService(userStore)
	userHandler := transport.NewUserHandler(userService)

	// Configurar las rutas http
	http.HandleFunc("/books", bookHandler.HandleBooks)
	http.HandleFunc("/books/", bookHandler.HandleBookByID)

	http.HandleFunc("/users", userHandler.HandleUsers)
	http.HandleFunc("/users/email/", userHandler.HandleUserByEmail)
	http.HandleFunc("/users/", userHandler.HandleUserByID)

	fmt.Println("Servidor ejecutandose en http://localhost:8080")
	fmt.Println("API Endpints:")
	fmt.Println("---------------------------------------------------")
	fmt.Println("   GET     /books      - Obtener todos los libros")
	fmt.Println("   POST    /books      - Crear un nuevo libro")
	fmt.Println("   GET     /books/{id} - Obtener un libro por ID")
	fmt.Println("   PUT     /books      - Actualizar un libro")
	fmt.Println("   DELETE  /books      - Eliminar un libro")

	fmt.Println("---------------------------------------------------")
	fmt.Println("   GET     /users      - Obtener todos los usuarios")
	fmt.Println("   POST    /users      - Crear un nuevo usuario")
	fmt.Println("   GET     /users/{id} - Obtener un usuario por ID")
	fmt.Println("   GET     /users/email/{email} - Obtener un usuario por email")
	fmt.Println("   GET     /users?email={email}  - Obtener un usuario por email")
	fmt.Println("   PUT     /users      - Actualizar un usuario")
	fmt.Println("   DELETE  /users      - Eliminar un usuario")

	// Empezar y escuchar al servidor
	log.Fatal(http.ListenAndServe(":8080", nil))
}
