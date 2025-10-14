# BSmart Backend Challenge

Una API RESTful integral con comunicación WebSocket en tiempo real para la gestión de productos y categorías, construida con Go, PostgreSQL, y siguiendo los principios de Arquitectura Limpia.

## 🌐 Demo en Vivo

**URL Base de la API**: https://bsmart-backend-challenge-production.up.railway.app

**Documentación**: https://bsmart-backend-challenge-production.up.railway.app/swagger/index.html

**Endpoint WebSocket**: wss://bsmart-backend-challenge-production.up.railway.app/ws

## 🚀 Características

- **Operaciones CRUD Completas** para productos y categorías
- **Notificaciones WebSocket en Tiempo Real** para todos los cambios de datos
- **Autenticación JWT** con control de acceso basado en roles (Admin/Cliente)
- **Búsqueda y Filtrado Avanzado** con paginación y ordenamiento
- **Seguimiento del Historial de Productos** con registro automático de cambios de precio/stock
- **Documentación API Integral** con Swagger/OpenAPI
- **Listo para Producción** con contenedorización Docker
- **Pruebas Extensivas** con pruebas unitarias, de integración y end-to-end

## 🏗️ Arquitectura

El proyecto sigue los principios de **Arquitectura Limpia** con clara separación de responsabilidades:

```
├── cmd/                    # Puntos de entrada de la aplicación
│   ├── server/            # Aplicación principal del servidor
│   └── seeder/            # Utilidad de sembrado de base de datos
├── internal/              # Código privado de la aplicación
│   ├── config/           # Gestión de configuración
│   ├── database/         # Conexión a base de datos y migraciones
│   ├── domain/           # Entidades de negocio y DTOs
│   ├── handler/          # Manejadores HTTP (controladores)
│   ├── middleware/       # Middleware HTTP
│   ├── repository/       # Capa de acceso a datos
│   ├── service/          # Capa de lógica de negocio
│   ├── server/           # Configuración del servidor y enrutamiento
│   └── websocket/        # Hub WebSocket y gestión de clientes
├── pkg/                  # Utilidades públicas/compartidas
├── docs/                 # Documentación API (Swagger/OpenAPI)
└── documentation/        # Documentación del proyecto
```

## 🛠️ Stack Tecnológico

- **Lenguaje**: Go 1.25.1
- **Framework Web**: Gin (enrutador HTTP y middleware)
- **Base de Datos**: PostgreSQL con ORM GORM
- **Autenticación**: Tokens JWT con golang-jwt/jwt/v5
- **WebSockets**: Gorilla WebSocket para comunicación en tiempo real
- **Configuración**: Viper para gestión de entorno
- **Logging**: Logrus con logging JSON estructurado
- **Documentación**: Swagger/OpenAPI
- **Contenedorización**: Docker & Docker Compose
- **Pruebas**: Testify con mocking integral

## 🚀 Inicio Rápido

### Prerrequisitos

- Go 1.25.1 o posterior
- PostgreSQL 12+ (o usar Docker)
- Git

### Opción 1: Docker (Recomendado)

1. **Clonar el repositorio**
   ```bash
   git clone https://github.com/develpudu/bsmart-backend-challenge.git
   cd bsmart-backend-challenge
   ```

2. **Iniciar con Docker Compose**
   ```bash
   docker-compose up -d
   ```

3. **Sembrar la base de datos**
   ```bash
   docker-compose exec app ./seeder -all
   ```

4. **Acceder a la API**
   - API: http://localhost:8080
   - Verificación de Salud: http://localhost:8080/health
   - WebSocket: ws://localhost:8080/ws

### Opción 2: Desarrollo Local

1. **Clonar y configurar**
   ```bash
   git clone https://github.com/develpudu/bsmart-backend-challenge.git
   cd bsmart-backend-challenge
   cp .env.example .env
   ```

2. **Instalar dependencias**
   ```bash
   go mod download
   ```

3. **Configurar PostgreSQL**
   ```bash
   # Instalar PostgreSQL (macOS con Homebrew)
   brew install postgresql
   brew services start postgresql
   createdb bsmart_challenge
   ```

4. **Configurar entorno**
   Editar `.env` con tus credenciales de base de datos:
   ```env
   DATABASE_HOST=localhost
   DATABASE_PORT=5432
   DATABASE_USER=postgres
   DATABASE_PASSWORD=tu_contraseña
   DATABASE_DBNAME=bsmart_challenge
   ```

5. **Ejecutar la aplicación**
   ```bash
   # Usando Makefile (recomendado)
   make run
   
   # O directamente con Go
   go run cmd/server/main.go
   ```

6. **Sembrar la base de datos**
   ```bash
   # Usando Makefile (recomendado)
   make seed-all
   
   # O directamente con Go
   go run cmd/seeder/main.go -all
   ```

## 🛠️ Comandos de Desarrollo (Makefile)

El proyecto incluye un Makefile completo para facilitar el desarrollo:

```bash
# Ver todos los comandos disponibles
make help

# Desarrollo
make run              # Ejecutar el servidor de desarrollo
make build            # Construir el binario de la aplicación
make test             # Ejecutar todas las pruebas
make test-cover       # Ejecutar pruebas con cobertura
make test-api         # Ejecutar pruebas completas de la API

# Base de datos
make seed-all         # Sembrar todos los datos de prueba
make seed-users       # Sembrar solo usuarios de prueba
make seed-categories  # Sembrar solo categorías
make seed-products    # Sembrar solo productos
make clear-db         # Limpiar todos los datos de la base de datos

# Documentación
make swagger          # Generar documentación Swagger
make docs             # Abrir documentación de la API en el navegador

# Utilidades
make clean            # Limpiar artefactos de construcción
make fmt              # Formatear código Go
make lint             # Ejecutar linter (requiere golangci-lint)
make tidy             # Ordenar módulos Go
```

## 📖 Documentación Interactiva de la API

El proyecto incluye **documentación Swagger/OpenAPI** completa con capacidades de prueba interactiva:

### Acceder a Swagger UI
- **URL:** http://localhost:8080/swagger/index.html
- **Características:** Pruebas interactivas de API, ejemplos de request/response, autenticación
- **Endpoints:** 18 endpoints de API completamente documentados

### Generar Documentación
```bash
# Generar/actualizar documentación Swagger
make swagger

# Abrir documentación en el navegador
make docs
```

### Script de Pruebas de API
```bash
# Ejecutar pruebas completas de la API
make test-api

# Probar endpoints específicos
./scripts/test-api.sh health      # Solo health check
./scripts/test-api.sh auth        # Solo autenticación
./scripts/test-api.sh products    # Solo API de productos
./scripts/test-api.sh categories  # Solo API de categorías
```

## 📚 Documentación de la API

### Autenticación

Todas las operaciones de escritura requieren autenticación. Obtén un token JWT iniciando sesión:

```bash
# Registrar un nuevo usuario
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "usuarioprueba",
    "email": "prueba@example.com",
    "password": "password123",
    "role": "client"
  }'

# Iniciar sesión
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123"
  }'
```

Usar el token devuelto en el header de Authorization:
```bash
Authorization: Bearer <tu-jwt-token>
```

### API de Productos

#### Obtener Todos los Productos
```bash
GET /api/v1/products?page=1&page_size=20
```

#### Obtener Producto por ID
```bash
GET /api/v1/products/{id}
```

#### Crear Producto (Solo Admin)
```bash
POST /api/v1/products
Content-Type: application/json
Authorization: Bearer <token>

{
  "name": "iPhone 15 Pro",
  "description": "Último smartphone de Apple",
  "price": 999.99,
  "stock": 50,
  "category_ids": [1, 2]
}
```

#### Actualizar Producto (Solo Admin)
```bash
PUT /api/v1/products/{id}
Content-Type: application/json
Authorization: Bearer <token>

{
  "name": "iPhone 15 Pro Max",
  "price": 1099.99
}
```

#### Eliminar Producto (Solo Admin)
```bash
DELETE /api/v1/products/{id}
Authorization: Bearer <token>
```

#### Obtener Historial de Producto
```bash
GET /api/v1/products/{id}/history?start=2025-01-01T00:00:00Z&end=2025-12-31T23:59:59Z
```

#### Buscar Productos
```bash
GET /api/v1/products/search?q=iphone&min_price=500&max_price=1500&category_id=1&sort_by=price&sort_order=desc
```

### API de Categorías

#### Obtener Todas las Categorías
```bash
GET /api/v1/categories
```

#### Crear Categoría (Solo Admin)
```bash
POST /api/v1/categories
Content-Type: application/json
Authorization: Bearer <token>

{
  "name": "Electrónicos",
  "description": "Dispositivos y gadgets electrónicos"
}
```

### API de Búsqueda

#### Búsqueda Unificada
```bash
GET /api/v1/search?type=product&q=smartphone&page=1&page_size=10
GET /api/v1/search?type=category&q=electronics
```

### Endpoints de Administración

**⚠️ Aviso de Seguridad**: Estos endpoints requieren el header `X-Admin-Secret` y solo deben usarse para la configuración inicial del despliegue. Remover o asegurar estos endpoints en producción.

#### Estado de la Base de Datos
Verificar el estado actual de las tablas de la base de datos:
```bash
GET /api/v1/admin/status
X-Admin-Secret: tu-secreto-admin
```

#### Ejecutar Migraciones de Base de Datos
Ejecutar migraciones de base de datos de forma segura (maneja tablas existentes):
```bash
POST /api/v1/admin/migrate
X-Admin-Secret: tu-secreto-admin
```

#### Poblar Base de Datos
Poblar la base de datos con datos de prueba:
```bash
# Poblar preservando datos existentes
POST /api/v1/admin/seed
X-Admin-Secret: tu-secreto-admin

# Limpiar datos existentes y poblar desde cero
POST /api/v1/admin/seed?clear=true
X-Admin-Secret: tu-secreto-admin
```

**Ejemplos de Despliegue en Vivo:**
```bash
# Verificar estado de base de datos
curl -H "X-Admin-Secret: tu-secreto" \
  https://bsmart-backend-challenge-production.up.railway.app/api/v1/admin/status

# Ejecutar migraciones
curl -X POST -H "X-Admin-Secret: tu-secreto" \
  https://bsmart-backend-challenge-production.up.railway.app/api/v1/admin/migrate

# Poblar base de datos
curl -X POST -H "X-Admin-Secret: tu-secreto" \
  https://bsmart-backend-challenge-production.up.railway.app/api/v1/admin/seed
```

### API WebSocket

Conectar a `ws://localhost:8080/ws` para recibir eventos en tiempo real:

```javascript
const ws = new WebSocket('ws://localhost:8080/ws');

ws.onmessage = function(event) {
    const message = JSON.parse(event.data);
    console.log('Recibido:', message);
    
    switch(message.type) {
        case 'product_created':
            console.log('Nuevo producto:', message.data);
            break;
        case 'product_updated':
            console.log('Producto actualizado:', message.data);
            break;
        // Manejar otros tipos de eventos...
    }
};
```

## 🧪 Pruebas

### Pruebas Completas de la API
```bash
# Ejecutar suite completo de pruebas de API
make test-api

# Probar endpoints específicos
./scripts/test-api.sh health      # Health check
./scripts/test-api.sh auth        # Autenticación
./scripts/test-api.sh products    # CRUD de productos
./scripts/test-api.sh categories  # CRUD de categorías
./scripts/test-api.sh search      # Funcionalidad de búsqueda
./scripts/test-api.sh history     # Historial de productos
./scripts/test-api.sh admin       # Endpoints de administración
./scripts/test-api.sh websocket   # Conexión WebSocket
```

### Pruebas Unitarias y de Integración
```bash
# Ejecutar todas las pruebas de Go
make test

# Ejecutar pruebas con cobertura
make test-cover

# Ejecutar suites de pruebas específicas
go test ./internal/repository/... -v
go test ./internal/service/... -v
go test ./internal/handler/... -v

# Pruebas de integración
go test ./internal/repository/... -tags=integration
```



### Detalles de la Estructura del Proyecto

- **`cmd/`**: Puntos de entrada de la aplicación
- **`internal/config/`**: Gestión de configuración con Viper
- **`internal/database/`**: Conexión a base de datos, migraciones y seeders
- **`internal/domain/`**: Entidades de negocio, DTOs y mappers
- **`internal/handler/`**: Manejadores HTTP con validación integral
- **`internal/middleware/`**: Autenticación, CORS, logging y manejo de errores
- **`internal/repository/`**: Capa de acceso a datos con GORM
- **`internal/service/`**: Lógica de negocio con emisión de eventos WebSocket
- **`internal/websocket/`**: Hub de comunicación en tiempo real
- **`pkg/`**: Utilidades y helpers compartidos

## 🐳 Despliegue Docker

### Construir y Ejecutar
```bash
# Construir la imagen
docker build -t bsmart-backend .

# Ejecutar con docker-compose
docker-compose up -d

# Ver logs
docker-compose logs -f app

# Detener servicios
docker-compose down
```

### Despliegue en Producción
```bash
# Usar docker-compose de producción
docker-compose -f docker-compose.prod.yml up -d

# Escalar la aplicación
docker-compose up -d --scale app=3
```

## 🔒 Características de Seguridad

- **Autenticación JWT** con expiración configurable
- **Autorización Basada en Roles** (Admin/Cliente)
- **Limitación de Velocidad** en endpoints de API
- **Configuración CORS** con validación de origen
- **Validación de Entrada** con manejo integral de errores
- **Prevención de Inyección SQL** con declaraciones preparadas de GORM
- **Hash de Contraseñas** con bcrypt
- **Headers de Seguridad** vía proxy reverso Nginx

## 📊 Monitoreo y Observabilidad

### Verificaciones de Salud
- **Salud de la Aplicación**: `GET /health`
- **Salud de la Base de Datos**: Incluida en endpoint de salud
- **Estadísticas WebSocket**: `GET /api/v1/ws/stats`

### Logging
- **Logging JSON Estructurado** con Logrus
- **Logging de Petición/Respuesta** con IDs de correlación
- **Seguimiento de Errores** con stack traces
- **Métricas de Rendimiento** con duración de peticiones

### Métricas
```bash
# Obtener estadísticas WebSocket
curl http://localhost:8080/api/v1/ws/stats

# Verificación de salud con estado de base de datos
curl http://localhost:8080/health
```

## 🚀 Consideraciones de Producción

### Variables de Entorno
```env
# Servidor
SERVER_HOST=0.0.0.0
SERVER_PORT=8080

# Base de Datos
DATABASE_HOST=tu-host-db
DATABASE_PORT=5432
DATABASE_USER=tu-usuario-db
DATABASE_PASSWORD=tu-contraseña-segura
DATABASE_DBNAME=bsmart_challenge
DATABASE_SSLMODE=require

# JWT
JWT_SECRET=tu-clave-secreta-jwt-super-segura
JWT_EXPIRATION=24h

# Logging
LOGGER_LEVEL=info
LOGGER_FORMAT=json
```

### Optimización de Rendimiento
- **Pool de Conexiones**: Configurado para rendimiento óptimo de base de datos
- **Índices**: Creación automática de índices de rendimiento
- **Caché**: Integración Redis lista para futuras necesidades de caché
- **Limitación de Velocidad**: Límites de velocidad configurables por endpoint

### Escalado
- **Escalado Horizontal**: Diseño sin estado permite múltiples instancias
- **Balanceador de Carga**: Configuración Nginx incluida
- **Escalado de Base de Datos**: Soporte para réplicas de lectura listo
- **Escalado WebSocket**: Diseño de hub soporta clustering

## 🤝 Contribuir

1. Hacer fork del repositorio
2. Crear una rama de característica (`git checkout -b feature/caracteristica-increible`)
3. Hacer commit de tus cambios (`git commit -m 'Agregar característica increíble'`)
4. Hacer push a la rama (`git push origin feature/caracteristica-increible`)
5. Abrir un Pull Request

### Guías de Desarrollo
- Seguir las mejores prácticas y convenciones de Go
- Escribir pruebas integrales para nuevas características
- Actualizar documentación para cambios de API
- Usar mensajes de commit convencionales
- Asegurar que todas las pruebas pasen antes de enviar

## 📝 Licencia

Este proyecto está licenciado bajo la Licencia MIT - ver el archivo [LICENSE](LICENSE) para detalles.

## 🆘 Solución de Problemas

### Problemas Comunes

**Falló la Conexión a Base de Datos**
```bash
# Verificar que PostgreSQL esté ejecutándose
brew services list | grep postgresql

# Verificar conexión
psql -h localhost -U postgres -d bsmart_challenge
```

**Puerto Ya en Uso**
```bash
# Encontrar proceso usando puerto 8080
lsof -i :8080

# Matar el proceso
kill -9 <PID>
```

**Problemas de Conexión WebSocket**
- Asegurar que no haya firewall bloqueando conexiones WebSocket
- Verificar consola del navegador para errores de conexión
- Verificar formato de URL WebSocket

**Problemas Docker**
```bash
# Limpiar recursos Docker
docker-compose down -v
docker system prune -f

# Reconstruir contenedores
docker-compose build --no-cache
```

### Obtener Ayuda

- Verificar la [Documentación de API](docs/) para especificaciones Swagger/OpenAPI
- Revisar [Documentación WebSocket](documentation/WEBSOCKET_ES.md)
- Verificar [Documentación de Base de Datos](documentation/DATABASE_ES.md)
- Ver [Documentación de Seeders](documentation/SEEDERS_ES.md)
- Revisar [Requerimientos del Challenge](documentation/CHALLENGE-BACKEND.md)
- Abrir un issue para bugs o solicitudes de características

## 📈 Hoja de Ruta

- [ ] Soporte API GraphQL
- [ ] Capa de caché Redis
- [ ] Integración Elasticsearch para búsqueda avanzada
- [ ] Métricas Prometheus
- [ ] Manifiestos de despliegue Kubernetes
- [ ] Versionado de API
- [ ] Soporte de carga de archivos para imágenes de productos
- [ ] Notificaciones por email
- [ ] Logging de auditoría
- [ ] Soporte multi-tenant

---

**Construido con ❤️ usando Go y principios de Arquitectura Limpia**