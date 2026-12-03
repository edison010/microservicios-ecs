# Microservicios en AWS ECS con Fargate y DynamoDB

Este proyecto tiene cuatro APIs, cada una escrita en un lenguaje distinto y en su propio contenedor. En local cada una guarda sus datos en su propia base SQLite con Docker Compose. En AWS las mismas imágenes corren en Amazon ECS con Fargate y cada una usa su propia tabla de Amazon DynamoDB. Ninguna comparte su base con las demás.

La base se elige con la variable `DB_BACKEND`: `sqlite` en local y `dynamodb` en AWS. El código de cada API es uno solo.

| API | Lenguaje | Qué hace | Puerto | Local (SQLite) | AWS (DynamoDB) |
|-----|----------|----------|--------|----------------|----------------|
| Users API | Python (FastAPI) | CRUD de usuarios | 8000 | users.db | users_table |
| Auth API | Java (Spring Boot) | Registro y login | 8001 | auth.db | auth_table |
| Orders API | Go (net/http) | CRUD de pedidos | 8002 | orders.db | orders_table |
| Products API | JavaScript (Express) | CRUD de productos | 8003 | products.db | products_table |

## Qué necesitas

Solo Docker Desktop, abierto y funcionando. No hace falta instalar Python, Java, Go ni Node: cada contenedor trae lo suyo.

## Cómo levantarlo

Desde la carpeta del proyecto:

```powershell
docker compose up -d --build
```

La primera vez tarda unos minutos porque descarga las imágenes y compila Java y Go. Para ver si los cuatro servicios están arriba:

```powershell
docker compose ps
```

Para ver los logs:

```powershell
docker compose logs -f
```

Para apagar todo sin perder los datos:

```powershell
docker compose down
```

Cuidado con `docker compose down -v`. La `-v` borra los volúmenes y con ellos todas las bases de datos.

## Probar las APIs desde el navegador

Cada API tiene una página de Swagger donde ves todos sus endpoints y puedes probarlos. Abre la página, elige un endpoint, pulsa "Try it out", cambia el ejemplo si quieres y pulsa "Execute".

| API | Interfaz gráfica |
|-----|------------------|
| Users | http://localhost:8000/docs |
| Auth | http://localhost:8001/docs |
| Orders | http://localhost:8002/docs |
| Products | http://localhost:8003/docs |

En Users (FastAPI) y Auth (springdoc) la página se genera sola a partir del código. En Go y JavaScript la especificación está escrita a mano en `docs/openapi.json`. La página de Swagger se carga desde internet, así que el navegador necesita conexión.

## Endpoints

Todas las respuestas son JSON.

Users API, puerto 8000:

| Método | Ruta | Qué hace |
|--------|------|----------|
| POST | /users | Registra un usuario (`name`, `email`, `password`) |
| GET | /users | Lista todos los usuarios |
| GET | /users/{id} | Muestra un usuario |
| PUT | /users/{id} | Cambia los campos que envíes |
| DELETE | /users/{id} | Borra un usuario |

La contraseña se guarda con hash y nunca aparece en las respuestas.

Auth API, puerto 8001:

| Método | Ruta | Qué hace |
|--------|------|----------|
| GET | /auth/health | Dice si la API está viva |
| POST | /auth/register | Guarda un usuario y su contraseña |
| POST | /auth/login | Responde `valid: true` (200) o `valid: false` (401) |
| GET | /auth/logins | Muestra los últimos intentos de login |

Orders API, puerto 8002:

| Método | Ruta | Qué hace |
|--------|------|----------|
| POST | /orders | Crea un pedido (`customer`, `product`, `quantity`, `total`) |
| GET | /orders | Lista los pedidos |
| GET | /orders/{id} | Muestra un pedido |
| PATCH | /orders/{id}/status | Cambia el estado: pending, paid, shipped, delivered o cancelled |
| DELETE | /orders/{id} | Borra un pedido |

Products API, puerto 8003:

| Método | Ruta | Qué hace |
|--------|------|----------|
| POST | /products | Registra un producto (`name`, `price`, y si quieres `description` y `stock`) |
| GET | /products | Lista los productos |
| GET | /products/{id} | Muestra un producto |
| PUT | /products/{id} | Cambia los campos que envíes |
| DELETE | /products/{id} | Borra un producto |

Si algo sale mal, la respuesta trae un código: 400 si el JSON o el id no son válidos, 404 si el registro no existe, 409 si está repetido y 422 si un dato no cumple las reglas.

## Probar desde PowerShell

```powershell
$h = @{ "Content-Type" = "application/json" }

Invoke-RestMethod -Method Post http://localhost:8000/users -Headers $h -Body '{"name":"Ana","email":"ana@mail.com","password":"secreto1"}'
Invoke-RestMethod http://localhost:8000/users

Invoke-RestMethod -Method Post http://localhost:8001/auth/register -Headers $h -Body '{"username":"ana","password":"secreto1"}'
Invoke-RestMethod -Method Post http://localhost:8001/auth/login -Headers $h -Body '{"username":"ana","password":"secreto1"}'

Invoke-RestMethod -Method Post http://localhost:8002/orders -Headers $h -Body '{"customer":"Ana","product":"Teclado","quantity":2,"total":99.8}'
Invoke-RestMethod -Method Patch http://localhost:8002/orders/1/status -Headers $h -Body '{"status":"shipped"}'

Invoke-RestMethod -Method Post http://localhost:8003/products -Headers $h -Body '{"name":"Teclado","price":49.9,"stock":10}'
Invoke-RestMethod http://localhost:8003/products
```

## Comprobar que los datos no se pierden

1. Crea algunos registros en las cuatro APIs.
2. Borra los contenedores con `docker compose down`.
3. Vuelve a crearlos con `docker compose up -d`.
4. Consulta otra vez `/users`, `/auth/logins`, `/orders` y `/products`. Los datos siguen ahí.

Esto funciona porque cada base vive en un volumen de Docker (`users_data`, `auth_data`, `orders_data`, `products_data`) y no dentro del contenedor. El contenedor se puede borrar; el volumen se queda.

Para ver que cada servicio solo tiene su propia base:

```powershell
docker compose exec users-api ls /data
```

```powershell
docker volume ls --filter name=microservices
```

## Cómo está organizado el código

```
docker-compose.yml   levanta los 4 servicios y crea los 4 volúmenes
users-api/           Python: app/main.py (rutas), repository.py (SQL), schemas.py (validación)
auth-api/            Java: AuthController (rutas), AuthRepository (SQL), PasswordHasher
orders-api/          Go: main.go, internal/order/ (handler, repository, model), docs/
products-api/        JavaScript: src/server.js, productRoutes.js, productRepository.js, docs/
```

En las cuatro APIs las rutas, el SQL y la validación van en archivos separados. Cada API crea sus tablas al arrancar si todavía no existen. Las consultas usan parámetros para evitar inyección SQL, y los contenedores corren con un usuario sin permisos de root.

Las APIs no se hablan entre sí; la actividad no lo pide. Por eso la Auth API tiene su propia tabla de credenciales, separada de los usuarios de la Users API.

## Despliegue en AWS

```
Internet ──> ECS cluster microservicios-cluster (Fargate)
               ├─ users-api    :8000 ──> DynamoDB users_table
               ├─ auth-api     :8001 ──> DynamoDB auth_table
               ├─ orders-api   :8002 ──> DynamoDB orders_table
               └─ products-api :8003 ──> DynamoDB products_table
Imágenes: Amazon ECR (un repositorio por API)   Logs: CloudWatch /ecs/<api>
```

| Pieza | Configuración |
|-------|---------------|
| ECR | Repositorios `users-api`, `auth-api`, `orders-api` y `products-api`, con escaneo al subir |
| DynamoDB | Una tabla por API, clave de partición `pk` (String), pago por uso |
| IAM | `ms-ecs-execution-role` descarga imágenes y envía logs. Cada API tiene su rol de tarea (`ms-<api>-task-role`) con permiso solo sobre su tabla |
| ECS | Cluster `microservicios-cluster`, un servicio Fargate por API, 1 tarea cada uno, con IP pública |
| Red | Grupo de seguridad `ms-apis-sg` con los puertos 8000 a 8003 abiertos |
| Logs | Grupos `/ecs/users-api`, `/ecs/auth-api`, `/ecs/orders-api` y `/ecs/products-api` en CloudWatch |

Las APIs no llevan claves de AWS: las credenciales salen del rol de la tarea. Las definiciones de tarea están en `aws/task-definitions/`.

### Variables de entorno

| Variable | Local | AWS |
|----------|-------|-----|
| `DB_BACKEND` | `sqlite` | `dynamodb` |
| `DB_PATH` | `/data/<api>.db` | no se usa |
| `DYNAMODB_TABLE` | no se usa | `<api>_table` |
| `AWS_REGION` | no se usa | `us-east-1` |

### Subir las imágenes a ECR

Desde tu computadora, con Docker y la AWS CLI configurada:

```bash
AWS_ACCOUNT_ID=<tu-cuenta> AWS_REGION=us-east-1 ./aws/push-ecr.sh
```

El script inicia sesión en ECR con `aws ecr get-login-password`, construye cada imagen, la etiqueta y la sube. También se puede construir en AWS CodeBuild con `buildspec.yml`.

### Probar en AWS

Cada servicio tiene una IP pública que se ve en ECS > Clusters > microservicios-cluster > Tasks. Por ejemplo:

```bash
curl http://<ip-users>:8000/users
curl -X POST http://<ip-products>:8003/products -H "content-type: application/json" -d '{"name":"Teclado","price":25,"stock":10}'
```

Para comprobar que los datos no se pierden, detén la tarea (ECS la reemplaza sola) y vuelve a consultar con la IP nueva: los registros siguen en DynamoDB.

### Limpiar

Al terminar, borra los servicios, el cluster, las tablas, los repositorios de ECR, los roles y los grupos de logs para no generar costos.
