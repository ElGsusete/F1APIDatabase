# F1 Database

API REST y proceso de ingesta para consultar datos de pilotos de F1. Los datos se obtienen desde [f1api.dev](https://f1api.dev), se cargan en **MongoDB** y se exponen mediante una API HTTP en Go.

## Qué incluye el proyecto

- **API** (`cmd/api`): servidor HTTP que permite listar y consultar pilotos por ID, con filtros y ordenación.
- **Ingest** (`cmd/ingest`): proceso que descarga temporadas, campeones y resultados desde la API externa, calcula estadísticas por piloto y los guarda/actualiza en MongoDB. Usa caché en disco para no repetir peticiones.
- **MongoDB**: base de datos donde se persisten los pilotos (base `f1`, colección `drivers`).

Todo se orquesta con **Docker Compose**: tres servicios (`mongodb`, `api`, `ingest`) listos para construir y levantar en local.

---

## Requisitos

- **Go 1.21+** (si quieres ejecutar sin Docker).
- **Docker** y **Docker Compose** (recomendado para usar la pila completa).

---

## Estructura del repositorio

```
.
├── cmd/
│   ├── api/          # Entrada del servidor HTTP (GET /drivers, /drivers/{id})
│   ├── export/       # Exporta la BD a seed/drivers.json (para primera carga)
│   └── ingest/       # Entrada del proceso de ingesta (llena MongoDB desde f1api.dev)
├── seed/
│   └── drivers.json  # Pilot data para primera carga (generar con go run ./cmd/export)
├── internal/
│   ├── driver/       # Modelo Driver e identificación (id por apellido)
│   ├── ergast/       # Tipos y clientes legacy/Ergast (si se usa)
│   ├── f1api/        # Cliente HTTP para f1api.dev + caché en disco
│   └── store/        # Acceso a MongoDB (drivers: list, get by id, upsert)
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
└── README.md
```

- **`docker-compose.yml`**: define los servicios `mongodb`, `api` e `ingest`, volúmenes y variables de entorno.
- **`Dockerfile`**: imagen multi-stage (build en Go 1.21-alpine, runtime Alpine) que genera los binarios `/api` y `/ingest` y los expone en una sola imagen para Compose.

---

## Ejecución en local (sin Docker)

1. **MongoDB** debe estar corriendo (por ejemplo en `localhost:27017`).
2. Instalar dependencias y ejecutar:

```bash
go mod download
go run ./cmd/api
```

La API quedará en `http://localhost:8080`. Para la ingesta:

```bash
export MONGODB_URI=mongodb://localhost:27017
export F1API_CACHE_DIR=f1api_cache   # opcional, carpeta de caché
go run ./cmd/ingest
```

---

## Ejecución con Docker (recomendado)

### Construir las imágenes

```bash
docker compose build
```

Construye la imagen que usan los servicios `api` e `ingest` (el servicio `mongodb` usa la imagen oficial `mongo:7`).

### Levantar toda la pila

```bash
docker compose up -d
```

- Crea la red y los volúmenes `mongodb_data` y `f1api_cache`.
- Arranca **mongodb** (puerto `27017`), **api** (puerto `8080`) e **ingest**. El servicio `ingest` es un proceso que se ejecuta una vez: cuando termina de cargar los datos, el contenedor pasa a estado "exited"; es normal. MongoDB y la API siguen activos.

Si quieres construir y levantar en un solo paso:

```bash
docker compose up -d --build
```

### Ejecutar solo la ingesta (con MongoDB ya levantado)

Si prefieres que `ingest` no se ejecute al hacer `up`, puedes levantar solo MongoDB y la API y luego lanzar la ingesta a mano:

```bash
docker compose up -d mongodb api
docker compose run --rm ingest
```

`--rm` elimina el contenedor de `ingest` al terminar. La caché de la API externa se guarda en el volumen `f1api_cache`.

### Comprobar estado y logs

```bash
docker compose ps
docker compose logs -f
```

### Datos de arranque (seed) para primera carga

Si la base de datos está vacía (por ejemplo en un despliegue nuevo o tras clonar el repo), la API carga automáticamente los pilotos desde el archivo **`seed/drivers.json`** al arrancar. Así el usuario no tiene que ejecutar la ingesta ni descargar datos de f1api.dev en la primera petición.

**Generar el seed desde tu BD actual** (una vez que ya tengas datos, por ejemplo tras `docker compose run --rm ingest`):

```bash
# Con MongoDB en marcha (p. ej. docker compose up -d mongodb)
# Linux/macOS:
export MONGODB_URI=mongodb://localhost:27017
go run ./cmd/export
```

En **Windows (PowerShell)**:
```powershell
$env:MONGODB_URI="mongodb://localhost:27017"; go run ./cmd/export
```

Eso escribe `seed/drivers.json` con todos los pilotos. Haz commit de ese archivo y súbelo a GitHub; en cualquier despliegue nuevo (Docker o cloud) la API tendrá datos desde el primer arranque.

- **Variable opcional:** `SEED_FILE` — ruta al JSON de seed (en Docker por defecto `/seed/drivers.json`).

---

## API HTTP

Base URL (con Docker): `http://localhost:8080`.

La API está documentada en **OpenAPI 3.0**. Para ver la documentación en el navegador, entra en:

- **`http://localhost:8080/docs`** — Swagger UI integrado (lista de endpoints, ejemplos y “Try it out”).

También puedes usar el archivo `openapi.yaml` del repositorio en [Swagger Editor](https://editor.swagger.io/), [Redoc](https://redocly.github.io/redoc/) o extensiones de VS Code/Cursor.

### Listar pilotos

- **`GET /drivers`**
  - Query params opcionales:
    - `country`: filtrar por nacionalidad (ej. `Spanish`, `British`).
    - `championsOnly`: si `true` o `1`, solo pilotos con al menos un campeonato mundial (`championships >= 1`).
    - `sortBy`: `championships`, `raceWins`, `debutYear`, `name`.
    - `desc`: `true` o `1` para orden descendente.
    - `limit`: máximo de resultados (por defecto 100).
    - `offset`: número de resultados a saltar (paginación).

Ejemplo: `GET /drivers?country=Spanish&sortBy=raceWins&desc=true&limit=10`  
Modo fácil (solo campeones): `GET /drivers?championsOnly=true&limit=500`

### Obtener un piloto por ID

- **`GET /drivers/{id}`**
  - `id`: identificador del piloto (ej. `alonso`, `hamilton`). Devuelve 404 si no existe.

Las respuestas son JSON con la estructura del modelo (ver `internal/driver/driver.go`): `id`, `name`, `firstTeam`, `lastTeam`, `country`, `number`, `debutYear`, `championships`, `races`, `raceWins`, `podiums`.

---

## Proceso de ingesta

El comando `ingest`:

1. Se conecta a MongoDB (reintentos si no está listo).
2. Usa el cliente de [f1api.dev](https://f1api.dev) con una carpeta de caché (`F1API_CACHE_DIR`, en Docker: `/cache` → volumen `f1api_cache`) para no repetir peticiones.
3. Obtiene temporadas, campeones por temporada y lista de pilotos por año.
4. Para cada piloto, descarga resultados por temporada, calcula estadísticas (primer/último equipo, carreras, victorias, podios, año de debut, campeonatos) y hace **upsert** en la colección `drivers` de la base `f1`.

Puedes ejecutarlo varias veces; los datos se actualizan por ID. La caché acelera ejecuciones posteriores.

---

## Limpiar contenedores e imágenes (sin borrar caché ni datos)

Para quitar solo los contenedores y las imágenes construidas por este proyecto, **sin** borrar volúmenes (datos de MongoDB y caché de la API):

```bash
docker compose down --rmi local
```

- Elimina contenedores y red del proyecto.
- Elimina solo las imágenes “locales” (las que construye este `docker-compose`). La imagen `mongo:7` no se borra.
- No usa `-v`, así que `mongodb_data` y `f1api_cache` se mantienen.

Para volver a desplegar desde cero (con la misma caché y datos):

```bash
docker compose build
docker compose up -d
```

---

## Variables de entorno

| Variable          | Uso                             | Ejemplo / defecto                                                       |
| ----------------- | ------------------------------- | ----------------------------------------------------------------------- |
| `MONGODB_URI`     | Conexión a MongoDB              | `mongodb://mongodb:27017` (Docker), `mongodb://localhost:27017` (local) |
| `PORT`            | Puerto del servidor API         | `8080`                                                                  |
| `SEED_FILE`       | Ruta al JSON de pilotos para primera carga (si la BD está vacía) | En Docker: `/seed/drivers.json` |
| `F1API_CACHE_DIR` | Carpeta de caché para f1api.dev | En Docker: `/cache` (volumen); en local: `f1api_cache`                  |

En `docker-compose.yml` ya están definidas para cada servicio.

---

## Licencia

Ajusta según tu criterio (MIT, Apache 2.0, etc.). Si subes el repo a GitHub, conviene indicar la licencia en el README o en un archivo `LICENSE`.
