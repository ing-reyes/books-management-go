# Books API en Go

API HTTP sencilla para administrar libros, escrita con una arquitectura por capas y SQLite.

## Ejecucion rapida

Desde la raiz del proyecto:

```powershell
go run .
```

La aplicacion abre o crea `books.db`, crea las tablas `books` y `users` si no existen y escucha en `http://localhost:8080`.

## Endpoints

| Metodo | Ruta | Accion |
|---|---|---|
| `GET` | `/books` | Obtener todos los libros |
| `POST` | `/books` | Crear un libro |
| `GET` | `/books/{id}` | Obtener un libro por ID |
| `PUT` | `/books/{id}` | Actualizar un libro |
| `DELETE` | `/books/{id}` | Eliminar un libro |
| `GET` | `/users` | Obtener todos los usuarios |
| `POST` | `/users` | Crear un usuario |
| `GET` | `/users/{id}` | Obtener un usuario por ID |
| `GET` | `/users/email/{email}` | Obtener un usuario por email |
| `GET` | `/users?email={email}` | Obtener un usuario por email |
| `PUT` | `/users/{id}` | Actualizar un usuario |
| `DELETE` | `/users/{id}` | Eliminar un usuario |

Ejemplo de libro:

```json
{
  "title": "Clean Code",
  "author": "Robert C. Martin"
}
```

Ejemplo de usuario:

```json
{
  "username": "ana",
  "email": "ana@example.com",
  "password": "secreto"
}
```

El email de un usuario debe ser unico.

## Como funciona la aplicacion

El flujo esta dividido en cuatro responsabilidades y se aplica tanto a libros como a usuarios:

```text
HTTP/JSON
   |
   v
transport (BookHandler / UserHandler)
   |  llama a
   v
service (Service / UserService)
   |  llama mediante store.Store / store.UserStore
   v
store (implementacion SQL)
   |  usa
   v
database/sql + SQLite

model (Book / User) es usado por todas las capas que representan esos recursos.
```

Las carpetas corresponden a estas responsabilidades:

- `internal/model`: datos compartidos: los structs `Book` y `User`.
- `internal/store`: acceso a SQLite y operaciones CRUD de libros y usuarios.
- `internal/service`: validaciones y logica de la aplicacion.
- `internal/transport`: HTTP, decodificacion/codificacion JSON y seleccion de metodos/rutas.
- `main.go`: composicion de todo: crea DB, store, service y handler.

## Orden real de dependencias

Hay dos ordenes distintos que conviene no mezclar:

1. **Orden de construccion**, cuando arranca el programa.
2. **Orden de ejecucion**, cuando llega una peticion HTTP.

### 1. Orden de construccion: de abajo hacia arriba

En `main.go`, las dependencias se crean asi:

```go
db
bookStore := store.New(db)
bookService := service.New(bookStore)
bookHandler := transport.New(bookService)

userStore := store.NewUser(db)
userService := service.NewUserService(userStore)
userHandler := transport.NewUserHandler(userService)
```

Esto no significa que Go “inyecta” los objetos por si solo. No hay contenedor de dependencias ni framework de inversion de control: `main` llama a constructores y pasa los resultados manualmente.

El orden no puede invertirse:

```text
*sql.DB
  |
  | se pasa a
  v
store.Store
  |
  | se pasa a
  v
*service.Service
  |
  | se pasa a
  v
*transport.BookHandler
```

#### Paso 1: crear `*sql.DB`

`sql.Open("sqlite3", "./books.db")` crea el manejador de base de datos.

Aunque el nombre sugiera una conexion abierta inmediata, `*sql.DB` representa un pool manejado por `database/sql`; las conexiones necesarias se crean segun se usan.

#### Paso 2: crear el store

```go
bookStore := store.New(db)
```

La firma actual es:

```go
func New(db *sql.DB) Store
```

Por tanto, `store.New` necesita primero una DB y devuelve un valor que satisface `store.Store`. El store concreto guarda la DB en su campo interno:

```go
type store struct {
    db *sql.DB
}
```

Aqui `Store` es una interfaz:

```go
type Store interface {
    GetAll() ([]*model.Book, error)
    // ...
}
```

El tipo concreto `store` implementa implicitamente esa interfaz; no necesita una declaracion como `implements Store`. Si sus metodos coinciden con los de la interfaz, ya la satisface.

#### Paso 3: crear el service

```go
bookService := service.New(bookStore)
```

`service.New` recibe `store.Store`, no una conexion SQL ni necesariamente la implementacion concreta:

```go
func New(s store.Store) *Service
```

El service guarda esa dependencia en su campo:

```go
type Service struct {
    store store.Store
}
```

Esto permite cambiar la implementacion de persistencia si satisface la interfaz `store.Store`. El resto del service no necesita conocer SQLite ni SQL.

#### Paso 4: crear el handler

```go
bookHandler := transport.New(bookService)
```

`transport.New` recibe `*service.Service` y el handler lo guarda:

```go
type BookHandler struct {
    service *service.Service
}
```

Finalmente `main` registra los metodos del handler en `http.HandleFunc`.

### Dependencias y package por package

La dependencia de paquetes debe entenderse como “quien necesita importar a quien”:

```text
model
  ^  (store importa model)
store
  ^  (service importa store y model)
service
  ^  (transport importa service y model)
transport
  ^  (main importa transport, service y store)
main
```

Esta direccion evita ciclos. Por ejemplo, `store` no debe importar `transport`, y `transport` no debe ejecutar SQL directamente.

El orden de paquetes tambien se refleja en Go: el compilador no permite importar paquetes formando un ciclo.

### 2. Orden de ejecucion: de arriba hacia abajo

Una peticion `POST /books` recorre las capas en esta direccion:

```text
net/http
  -> BookHandler.HandleBooks
  -> model.Book
  -> Service.CreateBook
  -> store.Store.Create
  -> implementacion SQL del store
  -> SQLite
```

El recorrido resumido:

1. `net/http` recibe `POST /books`.
2. `BookHandler.HandleBooks` decodifica el JSON en `model.Book`.
3. `Service.CreateBook` valida titulo y autor.
4. Si la validacion pasa, llama a `s.store.Create(&book)`.
5. Como `s.store` contiene la implementacion creada por `store.New`, se ejecuta el metodo SQL del store.
6. SQLite devuelve el ID generado y el store lo asigna a `book.ID`.
7. El resultado vuelve por service y handler.
8. El handler responde JSON con estado `201 Created`.

Para `GET /books/{id}`, el recorrido es similar: el handler parsea el ID, llama al service, el service llama al store y este consulta SQLite.

Una peticion para usuarios sigue el mismo recorrido: `UserHandler` -> `UserService` -> `UserStore` -> SQLite. Al crear un usuario, el service valida los campos requeridos y el store comprueba que el email no exista antes de insertar.

## Relacion con TypeScript y POO

Para alguien que viene de TypeScript con POO:

| Concepto de esta API | Analogía orientativa |
|---|---|
| `store.Store` | Un tipo/contrato de dependencia, parecido a una interfaz TypeScript |
| `store.New(db)` | Constructor/factory que recibe la DB y construye una implementacion |
| `type store struct` | Una implementacion concreta; no tiene exactamente el mismo rol que una `class` |
| `func (s *store) Create(...)` | Metodo asociado al tipo `store`, parecido a un metodo de instancia |
| `&store{db: db}` | El valor concreto con estado; `&` devuelve un puntero |
| Campo `store store.Store` | Referencia a una dependencia definida por contrato |
| `New(...)` | Convencion, no una palabra reservada de Go |

La diferencia principal es que Go no usa herencia de clases como mecanismo central. Normalmente compone structs y usa interfaces pequenas. Una implementacion satisface una interfaz por sus metodos, sin declarar que la implementa.

Otra diferencia importante: no existe un constructor universal. `New` es una convencion usada por el paquete. El usuario decide cuales llamadas a `New` hacer y en que orden.

## Punteros e interfaces en este proyecto

- `*sql.DB`: puntero al manejador de base de datos.
- `store.Store`: interfaz. La variable contiene la implementacion concreta creada por `store.New`.
- `*service.Service`: puntero al service.
- `*transport.BookHandler`: puntero al handler.
- `&book` o `*model.Book`: puntero a un libro cuando se pasa o modifica una instancia.

Un puntero permite que una capa reciba un objeto que puede tener estado o que puede ser actualizado; tambien evita copiar estructuras grandes. Go no convierte automaticamente todo en puntero: se elige segun el API y el tipo.

## Regla practica para recordar el orden

Si necesitas construir una cadena de dependencias:

> Primero crea el objeto mas externo y estable (la DB), luego pasalo a quien lo necesita (store), luego pasalo al siguiente nivel (service) y finalmente al nivel HTTP (handler).

Si necesitas seguir una peticion:

> Entra por transport, aplica logica en service y accede a datos por store.

## Comandos utiles

```powershell
go run .
go test ./...
go vet ./...
```

## Dependencias externas

- `github.com/mattn/go-sqlite3`: driver SQLite.
- `database/sql`: API estandar de Go para bases de datos.
- `net/http`: servidor y manejo HTTP de la biblioteca estandar.
