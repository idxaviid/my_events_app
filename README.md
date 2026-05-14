# myEvents — REST API en Go

API REST para gestión de eventos construida con **Go**, **Gin** y **SQLite**, siguiendo los principios de **Domain-Driven Design (DDD)** y **Arquitectura Hexagonal (Ports & Adapters)**.

---

## Índice

- [Descripción](#descripción)
- [Arquitectura](#arquitectura)
- [Estructura de carpetas](#estructura-de-carpetas)
- [Endpoints](#endpoints)
- [Requisitos previos](#requisitos-previos)
- [Configuración](#configuración)
- [Base de datos y migraciones](#base-de-datos-y-migraciones)
- [Levantar el proyecto](#levantar-el-proyecto)
- [Tests](#tests)
- [Documentación Swagger](#documentación-swagger)
- [Build de producción](#build-de-producción)

---

## Descripción

myEvents permite a los usuarios **crear y gestionar eventos** y **registrar asistentes**. Incluye autenticación mediante **JWT Bearer Token**.

**Stack tecnológico:**

| Herramienta | Uso |
|---|---|
| Go 1.25 | Lenguaje |
| Gin | Framework HTTP |
| SQLite | Base de datos |
| golang-migrate | Migraciones SQL |
| golang-jwt | Autenticación JWT |
| bcrypt | Hash de contraseñas |
| Swagger (swaggo) | Documentación API |
| Air | Hot reload en desarrollo |

---

## Arquitectura

El proyecto implementa **Arquitectura Hexagonal** (también llamada *Ports & Adapters*) combinada con principios de **DDD**. El objetivo es que la lógica de negocio sea completamente independiente de frameworks, bases de datos y transportes HTTP.

```
┌─────────────────────────────────────────────────────┐
│                   Mundo exterior                     │
│          (HTTP, SQLite, variables de entorno)        │
└──────────────────────┬──────────────────────────────┘
                       │
┌──────────────────────▼──────────────────────────────┐
│                  Capa de Adaptadores                 │
│   adapter/http/   ←──────────→   adapter/sqlite/    │
│   (handlers, middleware)         (repos concretos)   │
└──────────────────────┬──────────────────────────────┘
                       │  implementan interfaces de ↓
┌──────────────────────▼──────────────────────────────┐
│               Capa de Aplicación                     │
│   application/user  event  attendee  auth            │
│   (casos de uso, orquestación, reglas de negocio)   │
└──────────────────────┬──────────────────────────────┘
                       │  usa entidades e interfaces de ↓
┌──────────────────────▼──────────────────────────────┐
│                  Capa de Dominio                     │
│   domain/user   domain/event   domain/attendee       │
│   (entidades, interfaces de repositorio — puertos)  │
└─────────────────────────────────────────────────────┘
```

**Regla fundamental:** las dependencias solo apuntan hacia adentro. El dominio no conoce ni HTTP ni SQLite.

### Capas explicadas

| Capa | Responsabilidad | Dependencias externas |
|---|---|---|
| **domain/** | Entidades y puertos (interfaces de repositorio) | Ninguna |
| **application/** | Casos de uso: validaciones de negocio, orquestación | Solo dominio |
| **adapter/sqlite/** | Implementaciones concretas de repositorios con SQL | `database/sql`, SQLite |
| **adapter/http/** | Handlers HTTP, middleware JWT, DTOs de request | Gin, JWT |
| **api/http/** | Configuración de rutas y CORS | Gin |
| **cmd/api/** | Composition root: conecta todas las dependencias | Todo lo anterior |

### Errores de dominio

Los errores de aplicación están centralizados en `internal/application/errors.go` y los handlers HTTP los mapean a códigos de estado:

| Error | HTTP |
|---|---|
| `ErrNotFound` | 404 |
| `ErrForbidden` | 403 |
| `ErrConflict` | 409 |
| `ErrUnauthorized` | 401 |

---

## Estructura de carpetas

```
.
├── cmd/
│   ├── api/
│   │   ├── main.go          # Composition root (wireo de dependencias)
│   │   └── server.go        # Arranque del servidor HTTP
│   └── migrate/
│       ├── main.go          # CLI de migraciones
│       └── migrations/      # Archivos SQL up/down
├── docs/                    # Swagger autogenerado (swag)
├── internal/
│   ├── domain/              # ← Núcleo. Sin dependencias externas
│   │   ├── user/
│   │   │   ├── entity.go        # Entidad User
│   │   │   └── repository.go    # Puerto: interfaz UserRepository
│   │   ├── event/
│   │   │   ├── entity.go        # Entidad Event
│   │   │   └── repository.go    # Puerto: interfaz EventRepository
│   │   └── attendee/
│   │       ├── entity.go        # Entidad Attendee
│   │       └── repository.go    # Puerto: interfaz AttendeeRepository
│   ├── application/         # Casos de uso y lógica de negocio
│   │   ├── errors.go            # Errores semánticos compartidos
│   │   ├── user/service.go      # GetAll, Get, GetByEmail, Register
│   │   ├── event/service.go     # GetAll, Get, Create, Update, Delete
│   │   ├── attendee/service.go  # GetByEvent, Add, Remove, GetEventsByUser
│   │   └── auth/service.go      # Login → genera JWT
│   ├── adapter/             # Implementaciones concretas
│   │   ├── http/                # Adaptadores de entrada (HTTP)
│   │   │   ├── auth_handler.go
│   │   │   ├── user_handler.go
│   │   │   ├── event_handler.go
│   │   │   ├── middleware.go    # Auth JWT
│   │   │   └── context.go      # Helper: usuario del contexto Gin
│   │   └── sqlite/              # Adaptadores de salida (base de datos)
│   │       ├── user_repo.go
│   │       ├── event_repo.go
│   │       └── attendee_repo.go
│   ├── api/http/
│   │   └── router.go        # Rutas, grupos y CORS
│   ├── env/
│   │   └── env.go           # Lectura de variables de entorno
│   └── testutil/            # Mocks compartidos para tests
│       ├── mock_user_repo.go
│       ├── mock_event_repo.go
│       └── mock_attendee_repo.go
├── .air.toml                # Configuración de Air (hot reload)
├── .env                     # Variables de entorno locales (no subir a git)
├── go.mod
└── go.sum
```

---

## Endpoints

### Autenticación

| Método | Ruta | Descripción | Auth |
|---|---|---|---|
| `POST` | `/api/v1/auth/register` | Registrar usuario | — |
| `POST` | `/api/v1/auth/login` | Login → devuelve JWT | — |

### Eventos

| Método | Ruta | Descripción | Auth |
|---|---|---|---|
| `GET` | `/api/v1/events` | Listar todos los eventos | — |
| `GET` | `/api/v1/events/:id` | Obtener evento por ID | — |
| `POST` | `/api/v1/events` | Crear evento | ✓ |
| `PUT` | `/api/v1/events/:id` | Actualizar evento (solo owner) | ✓ |
| `DELETE` | `/api/v1/events/:id` | Eliminar evento (solo owner) | ✓ |

### Asistentes

| Método | Ruta | Descripción | Auth |
|---|---|---|---|
| `GET` | `/api/v1/events/:id/attendees` | Asistentes de un evento | — |
| `POST` | `/api/v1/events/:id/attendees/:userId` | Añadir asistente (solo owner) | ✓ |
| `DELETE` | `/api/v1/events/:id/attendees/:userId` | Eliminar asistente (solo owner) | ✓ |
| `GET` | `/api/v1/attendees/:id/events` | Eventos de un asistente | — |

### Usuarios

| Método | Ruta | Descripción | Auth |
|---|---|---|---|
| `GET` | `/api/v1/users` | Listar todos los usuarios | ✓ |

> Las rutas marcadas con ✓ requieren el header `Authorization: Bearer <token>`.

---

## Requisitos previos

- **Go 1.21+** instalado
- **gcc** (necesario para el driver SQLite con cgo): `sudo apt install gcc` en Ubuntu/Debian

---

## Configuración

Crea un fichero `.env` en la raíz del proyecto (o usa las variables de entorno de tu sistema):

```env
PORT=8080
JWT_SECRET=tu-clave-secreta-aqui
```

El proyecto carga automáticamente el `.env` al arrancar gracias a `godotenv/autoload`.

---

## Base de datos y migraciones

El proyecto usa **SQLite** con migraciones SQL gestionadas por `golang-migrate`.

### Esquema

```sql
users      (id, email, name, password)
events     (id, owner_id, name, description, date, location)
attendees  (id, user_id, event_id)
```

### Aplicar migraciones

```bash
# Crear las tablas (obligatorio antes del primer arranque)
go run ./cmd/migrate up

# Revertir la última migración
go run ./cmd/migrate down
```

### Crear una nueva migración

```bash
migrate create -ext sql -dir ./cmd/migrate/migrations -seq nombre_migracion
```

Esto genera dos ficheros en `cmd/migrate/migrations/`:
- `{N}_nombre_migracion.up.sql`
- `{N}_nombre_migracion.down.sql`

---

## Levantar el proyecto

### Con Air (hot reload — recomendado para desarrollo)

**Air** vigila los ficheros Go y reinicia el servidor automáticamente al detectar cambios.

**Opción 1 — usar el binario incluido en el proyecto:**

```bash
./bin/air
```

**Opción 2 — instalar Air globalmente:**

```bash
go install github.com/air-verse/air@latest
```

Asegúrate de que `$GOPATH/bin` está en tu `PATH`:

```bash
# Añade esta línea a ~/.bashrc o ~/.zshrc
export PATH=$PATH:$(go env GOPATH)/bin

# Recarga la configuración
source ~/.bashrc
```

Después simplemente ejecuta:

```bash
air
```

Air leerá automáticamente el `.air.toml` del proyecto y:
- Compilará con `go build -o ./tmp/main ./cmd/api`
- Reiniciará el servidor al guardar cualquier fichero `.go`
- Mostrará errores de compilación en color en la terminal

Para detener Air: `Ctrl+C`

### Sin Air

```bash
go run ./cmd/api
```

### Build manual

```bash
go build -o api ./cmd/api
./api
```

El servidor arranca en `http://localhost:8080` por defecto.

---

## Tests

Los tests unitarios cubren la **capa de aplicación** al completo usando el patrón **table-driven tests**.

### Ejecutar los tests

```bash
# Todos los tests
go test ./...

# Solo la capa de aplicación
go test ./internal/application/...

# Con output detallado
go test ./internal/application/... -v

# Con reporte de coverage
go test ./internal/application/... -cover
```

### Coverage

```
application/user     → 100%
application/event    → 100%
application/attendee → 100%
application/auth     → 100%
```

### Estructura de los tests

```
internal/
├── testutil/                    # Mocks compartidos (function-field based)
│   ├── mock_user_repo.go
│   ├── mock_event_repo.go
│   └── mock_attendee_repo.go
└── application/
    ├── user/service_test.go     # 11 casos: GetAll, Get, GetByEmail, Register
    ├── event/service_test.go    # 14 casos: GetAll, Get, Create, Update, Delete
    ├── attendee/service_test.go # 18 casos: GetByEvent, GetEventsByUser, Add, Remove
    └── auth/service_test.go     #  5 casos: Login (éxito, usuario no encontrado,
                                 #           contraseña incorrecta, error de firma)
```

### Patrón utilizado

Cada test sigue la misma estructura:

```go
func TestUpdate(t *testing.T) {
    tests := []struct {
        name    string
        repo    *testutil.MockEventRepo
        wantErr error
        // ...
    }{
        {name: "updates event successfully", ...},
        {name: "returns ErrNotFound when event does not exist", ...},
        {name: "returns ErrForbidden for wrong owner", ...},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            svc := event.NewService(tt.repo)
            _, err := svc.Update(...)
            if !errors.Is(err, tt.wantErr) {
                t.Fatalf(...)
            }
        })
    }
}
```

Los mocks usan **function fields** (sin generación de código), lo que permite configurar el comportamiento exacto en cada caso de test.

Para alcanzar el 100% de coverage en rutas de error de `bcrypt` y firma de JWT, los servicios exponen **functional options** de inyección:

```go
// Solo en tests — la API de producción no cambia
svc := user.NewService(repo, user.WithHashFunc(mockHashFn))
svc := auth.NewService(userSvc, secret, auth.WithTokenSigner(mockSignFn))
```

---

## Documentación Swagger

La documentación interactiva está disponible en:

```
http://localhost:8080/swagger/index.html
```

### Regenerar la documentación

Después de añadir o modificar anotaciones en los handlers, regenera los docs con:

```bash
swag init -g cmd/api/main.go --parseDependency --parseInternal
```

### Autenticación en Swagger UI

1. Haz login en `POST /api/v1/auth/login` y copia el token de la respuesta.
2. Haz clic en el botón **Authorize** (🔒) en la parte superior de Swagger UI.
3. Introduce el valor: `Bearer <tu-token>`
4. Confirma con **Authorize**. A partir de ahora todas las peticiones incluirán el header JWT.

---