# gcpfaqs-svc-sample

Plantilla/boilerplate para crear microservicios de GCPFAQs. Incluye una estructura
por capas, persistencia en PostgreSQL y dos interfaces de entrada: REST y gRPC.

El dominio `Replaceme` es un ejemplo para sustituir por el recurso del nuevo
servicio. Antes de reutilizar esta plantilla, cambia los nombres e identificadores
de ejemplo (`Replaceme`, `replaceme`, `gcpreplacemes-svc-replacemes` y
`gcpfaqs-svc-replacemes`) en el código, configuración, scripts y workflows.

## Tecnologías

- Go 1.27.4
- PostgreSQL 17 y GORM
- REST con `net/http`
- gRPC y Protocol Buffers
- Google Cloud Secret Manager para obtener el DSN en despliegues en GCP
- Docker y Cloud Build

## Estructura

```text
cmd/
  grpc/                 Entrada del servidor gRPC
  rest/                 Entrada del servidor REST
internal/
  domain/               Modelos, tipos, reglas de dominio y casos de uso
  infrastructure/
    grpc/               Adaptador y código gRPC generado
    persistence/        Repositorio PostgreSQL
    proto/              Definiciones Protocol Buffers
    rest/               Handlers y DTOs REST
bin/
  app/                  Scripts de arranque, tests y generación de protos
  database/             Scripts para PostgreSQL local
```

## Desarrollo local

Requisitos: Go 1.27.4, Docker con Docker Compose y, para generar los archivos
gRPC, `protoc`, `protoc-gen-go` y `protoc-gen-go-grpc`.

Desde el directorio `gcpfaqs-svc-sample`:

1. Inicia PostgreSQL en el puerto `5431`:

   ```bash
   make start-db
   ```

2. En otra terminal, inicia el servidor REST:

   ```bash
   make start-rest
   ```

   El servicio queda disponible en `http://localhost:8999`. Para iniciar el
   servidor gRPC en su lugar, usa `make start-grpc` (también escucha en el
   puerto `8999`; ejecuta solo uno de los dos servidores a la vez).

3. Ejecuta las pruebas con la base de datos local iniciada:

   ```bash
   make tests
   ```

4. Cuando termines, detén PostgreSQL:

   ```bash
   make stop-db
   ```

Los scripts locales configuran la conexión de desarrollo con usuario y
contraseña `postgres`, base de datos `gcpfaqs-svc-replacemes_test` y puerto
`5431`.

## Configuración

Los dos servidores requieren `SERVER_ADDRESS` y una conexión a PostgreSQL.

- `SERVER_ADDRESS`: dirección de escucha, por ejemplo `:8999`.
- `DATABASE_DSN`: DSN de PostgreSQL. Se usa como alternativa cuando no hay un
  secreto configurado.
- `GOOGLE_CLOUD_PROJECT` o `GCP_PROJECT` (opcional): si se define, el servicio
  intenta leer el secreto `replacemes-database-dsn` de Secret Manager. Si el
  secreto no existe, usa `DATABASE_DSN`. En GCP se necesita Application Default
  Credentials y permiso para acceder al secreto.

Ejemplo para ejecutar REST manualmente:

```bash
SERVER_ADDRESS=:8999 \
DATABASE_DSN='host=localhost port=5431 user=postgres password=postgres dbname=gcpfaqs-svc-replacemes_test sslmode=disable' \
go run ./cmd/rest
```

El repositorio crea/actualiza automáticamente la tabla `replacemes` al iniciar.

## API REST

Base URL: `http://localhost:8999`

| Método | Ruta | Acción |
| --- | --- | --- |
| `GET` | `/api/replacemes/health` | Comprueba que el servidor responde |
| `GET` | `/api/replacemes` | Lista los elementos |
| `GET` | `/api/replacemes/{id}` | Obtiene un elemento |
| `POST` | `/api/replacemes` | Crea un elemento |
| `PUT` | `/api/replacemes/{id}` | Actualiza un elemento |
| `DELETE` | `/api/replacemes/{id}` | Elimina un elemento |

Ejemplo de creación:

```bash
curl -X POST http://localhost:8999/api/replacemes \
  -H 'Content-Type: application/json' \
  -d '{
    "title": "Ejemplo de plantilla",
    "content": "Contenido de ejemplo para el recurso de la plantilla.",
    "poster": "https://example.com/poster.png",
    "tags": ["ejemplo", "plantilla"],
    "created_at": "2026-01-01T00:00:00Z",
    "updated_at": "2026-01-01T00:00:00Z"
  }'
```

La respuesta de creación incluye el `id` generado. El ejemplo de dominio valida
que `title` tenga entre 5 y 150 caracteres, `content` entre 10 y 10.000,
`poster` entre 10 y 250 y que `tags` contenga al menos una etiqueta. Para crear
o actualizar, envía también `created_at` y `updated_at` en formato RFC3339.

## gRPC y Protocol Buffers

La definición del servicio está en `internal/infrastructure/proto/model.proto`.
Para regenerar el código Go después de modificarla:

```bash
make proto
```

El servidor gRPC implementa `ReplacemeService` con operaciones de creación,
consulta, actualización, borrado y listado, además del servicio estándar de
health check.

## Docker y CI

El `Dockerfile` construye la aplicación REST y expone el puerto `8080`. Al
ejecutar el contenedor configura `SERVER_ADDRESS=:8080` y `DATABASE_DSN` para
conectar con PostgreSQL. La configuración de Cloud Build está en
`cloudbuild.yaml`; los workflows de GitHub Actions están en `.github/workflows/`.