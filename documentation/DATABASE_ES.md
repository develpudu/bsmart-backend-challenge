# Configuración de Base de Datos

## Resumen

La aplicación utiliza PostgreSQL como base de datos principal con GORM como ORM. La capa de base de datos incluye pool de conexiones, verificaciones de salud, migraciones automáticas e indexación personalizada para un rendimiento óptimo.

## Esquema de Base de Datos

La base de datos sigue un diseño normalizado con relaciones y restricciones apropiadas:

```mermaid
erDiagram
    USERS {
        uint id PK
        string username UK
        string email UK
        string password_hash
        string role
        timestamp created_at
        timestamp updated_at
    }
    
    CATEGORIES {
        uint id PK
        string name UK
        string description
        timestamp created_at
        timestamp updated_at
    }
    
    PRODUCTS {
        uint id PK
        string name
        string description
        decimal price
        int stock
        timestamp created_at
        timestamp updated_at
    }
    
    PRODUCT_CATEGORIES {
        uint product_id FK
        uint category_id FK
    }
    
    PRODUCT_HISTORIES {
        uint id PK
        uint product_id FK
        decimal price
        int stock
        timestamp changed_at
    }

    USERS ||--o{ PRODUCTS : "crea/actualiza"
    USERS ||--o{ CATEGORIES : "crea/actualiza"
    PRODUCTS ||--o{ PRODUCT_HISTORIES : "tiene historial"
    PRODUCTS }o--o{ CATEGORIES : "pertenece a"
    PRODUCT_CATEGORIES }o--|| PRODUCTS : "product_id"
    PRODUCT_CATEGORIES }o--|| CATEGORIES : "category_id"
```

### Relaciones Clave
- **Usuarios**: Gestionan productos y categorías (rastreado vía campos de auditoría)
- **Productos ↔ Categorías**: Relación muchos-a-muchos vía tabla de unión
- **Productos → Historial de Productos**: Uno-a-muchos para seguimiento de precio/stock
- **Restricciones Únicas**: Nombre de usuario, email, nombres de categorías
- **Índices**: Optimizados para búsqueda, filtrado y joins

## Configuración

La configuración de la base de datos se gestiona a través de variables de entorno:

```env
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=postgres
DATABASE_PASSWORD=password
DATABASE_DBNAME=bsmart_challenge
DATABASE_SSLMODE=disable
```

## Características

### Gestión de Conexiones
- **Pool de Conexiones**: Configurado con ajustes óptimos para uso en producción
- **Verificaciones de Salud**: Monitoreo integral de salud con seguimiento de latencia
- **Cierre Elegante**: Limpieza apropiada de conexiones al terminar la aplicación

### Sistema de Migraciones
- **Migración Automática**: Migración automática de esquema al iniciar
- **Índices Personalizados**: Índices optimizados para rendimiento en búsqueda y filtrado
- **Operaciones Seguras**: Creación concurrente de índices para evitar bloqueos

### Optimizaciones de Rendimiento
- **Configuración del Pool de Conexiones**:
  - Conexiones Inactivas Máximas: 10
  - Conexiones Abiertas Máximas: 100
  - Tiempo de Vida Máximo de Conexión: 1 hora
- **Índices Personalizados**:
  - Índices de búsqueda de texto completo para nombres de productos y categorías
  - Índices de rendimiento para campos de precio, stock y fecha
  - Índices de clave foránea para rendimiento óptimo de joins

## Monitoreo de Salud

El endpoint de verificación de salud de la base de datos proporciona:
- Estado de conexión y latencia
- Estadísticas del pool de conexiones
- Pruebas de ejecución de consultas
- Reporte detallado de errores

Acceder a información de salud en:
- `GET /health` - Salud general de la aplicación incluyendo base de datos
- Métricas específicas de base de datos incluidas en la respuesta

## Uso

### Inicialización
```go
// Inicializar base de datos con configuración
db, err := database.Initialize(&cfg.Database)
if err != nil {
    log.Fatal("Falló la inicialización de base de datos:", err)
}

// Inicializar con migraciones automáticas
db, err := database.InitializeWithMigrations(&cfg.Database, models...)
if err != nil {
    log.Fatal("Falló la inicialización de base de datos con migraciones:", err)
}
```

### Verificaciones de Salud
```go
// Verificar salud de la base de datos
status := db.CheckHealth()
if status.Status != "healthy" {
    log.Warn("Falló la verificación de salud de base de datos:", status.Message)
}

// Obtener estadísticas de conexión
stats := db.GetConnectionStats()
log.Info("Estadísticas del pool de conexiones:", stats)
```

## Configuración de Desarrollo

1. **Instalar PostgreSQL**:
   ```bash
   # macOS con Homebrew
   brew install postgresql
   brew services start postgresql
   
   # Crear base de datos
   createdb bsmart_challenge
   ```

2. **Configurar Entorno**:
   ```bash
   cp .env.example .env
   # Editar .env con tus credenciales de base de datos
   ```

3. **Ejecutar Aplicación**:
   ```bash
   # Usando Makefile (recomendado)
   make run
   
   # O directamente con Go
   go run cmd/server/main.go
   ```

La aplicación automáticamente:
- Se conectará a la base de datos
- Ejecutará migraciones
- Creará índices de rendimiento
- Iniciará el servidor con verificaciones de salud habilitadas

## Consideraciones de Producción

- Usar configuraciones de pool de conexiones apropiadas para tu carga
- Monitorear métricas del pool de conexiones regularmente
- Configurar monitoreo y alertas de base de datos
- Usar conexiones SSL en producción (`DATABASE_SSLMODE=require`)
- Implementar procedimientos apropiados de respaldo y recuperación
- Considerar réplicas de lectura para cargas de trabajo de alta lectura

## Comandos Útiles

### Usando Makefile
```bash
# Sembrar todos los datos de prueba
make seed-all

# Sembrar datos específicos
make seed-users
make seed-categories
make seed-products

# Limpiar base de datos
make clear-db
```

### Usando Go directamente
```bash
# Sembrar todos los datos
go run cmd/seeder/main.go -all

# Sembrar datos específicos
go run cmd/seeder/main.go -seed UserSeeder
go run cmd/seeder/main.go -seed CategorySeeder
go run cmd/seeder/main.go -seed ProductSeeder

# Limpiar datos
go run cmd/seeder/main.go -clear
```

## Solución de Problemas

### Problemas Comunes

**Error de Conexión a Base de Datos**
- Verificar que PostgreSQL esté ejecutándose
- Verificar credenciales en archivo `.env`
- Verificar que la base de datos existe

**Errores de Migración**
- Verificar permisos de usuario de base de datos
- Verificar que no haya conflictos de esquema
- Revisar logs para detalles específicos

**Problemas de Rendimiento**
- Monitorear estadísticas del pool de conexiones
- Verificar que los índices estén siendo utilizados
- Considerar ajustar configuraciones del pool

Para ayuda adicional, revisar los logs de la aplicación para mensajes de error detallados.