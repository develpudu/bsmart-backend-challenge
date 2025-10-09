# Seeders de Base de Datos

## Resumen

El sistema de seeders proporciona una forma conveniente de poblar la base de datos con datos de prueba para propósitos de desarrollo y testing. Incluye seeders para usuarios, categorías y productos con datos de muestra realistas.

## Seeders Disponibles

### UserSeeder
Crea usuarios de prueba con diferentes roles:
- **admin** (admin@bsmart.com) - Administrador con acceso completo
- **client1** (client1@example.com) - Usuario cliente regular
- **client2** (client2@example.com) - Usuario cliente regular  
- **testuser** (test@example.com) - Usuario de prueba adicional

Todos los usuarios tienen contraseñas seguras con hash bcrypt que se generan automáticamente.

### CategorySeeder
Crea 10 categorías de productos:
- Electrónicos
- Ropa
- Libros
- Hogar y Jardín
- Deportes y Aire Libre
- Salud y Belleza
- Juguetes y Juegos
- Automotriz
- Alimentos y Bebidas
- Suministros de Oficina

### ProductSeeder
Crea 20 productos de muestra con:
- Nombres y descripciones realistas
- Precios variados ($12.99 - $1199.99)
- Diferentes niveles de stock (15 - 500 unidades)
- Asociaciones de categorías (relaciones muchos-a-muchos)
- Entradas de historial de productos de muestra

## Uso

### Interfaz de Línea de Comandos

El sistema de seeders incluye una herramienta CLI dedicada:

```bash
# Sembrar todos los datos (recomendado para configuración inicial)
go run cmd/seeder/main.go -all

# Sembrar tipos de datos específicos
go run cmd/seeder/main.go -seed UserSeeder
go run cmd/seeder/main.go -seed CategorySeeder
go run cmd/seeder/main.go -seed ProductSeeder

# Limpiar todos los datos (útil para testing)
go run cmd/seeder/main.go -clear

# Mostrar ayuda
go run cmd/seeder/main.go -help
```

### Usando Makefile

Para conveniencia, usar los comandos Makefile proporcionados:

```bash
# Sembrar todos los datos
make seed-all

# Sembrar tipos específicos
make seed-users
make seed-categories
make seed-products

# Limpiar base de datos
make clear-db
```

### Uso Programático

También puedes usar seeders programáticamente en tu código:

```go
import (
    "bsmart-backend-challenge/internal/database/seeders"
    "bsmart-backend-challenge/internal/domain/models"
)

// Inicializar base de datos
db, err := database.InitializeWithMigrations(&cfg.Database, models.GetAllModels()...)
if err != nil {
    log.Fatal(err)
}

// Crear gestor de seeders
seederManager := seeders.NewSeederManager(db.GetDB())

// Sembrar todos los datos
if err := seederManager.SeedAll(); err != nil {
    log.Fatal(err)
}

// O sembrar datos específicos
if err := seederManager.SeedSpecific("UserSeeder"); err != nil {
    log.Fatal(err)
}
```

## Características de los Seeders

### Operaciones Idempotentes
- Los seeders verifican datos existentes antes de crear nuevos registros
- Seguro ejecutar múltiples veces sin crear duplicados
- Registra cuando omite registros existentes

### Datos de Prueba Realistas
- Los productos tienen precios y niveles de stock variados
- Las categorías están apropiadamente asociadas con productos relevantes
- El historial de productos incluye cambios realistas de precio/stock a lo largo del tiempo
- Las cuentas de usuario incluyen roles tanto de admin como de cliente

### Gestión de Dependencias
- Los seeders se ejecutan en el orden correcto (Usuarios → Categorías → Productos)
- Las relaciones de clave foránea se mantienen apropiadamente
- Las relaciones muchos-a-muchos se establecen correctamente

### Logging y Retroalimentación
- Logging detallado de operaciones de seeder
- Indicadores de progreso para operaciones de larga duración
- Reporte de errores con detalles específicos de fallas

## Flujo de Trabajo de Desarrollo

### Configuración Inicial
1. Configurar tu conexión de base de datos en `.env`
2. Ejecutar migraciones: `make run` (las migraciones se ejecutan automáticamente)
3. Sembrar datos de prueba: `make seed-all`

### Flujo de Trabajo de Testing
1. Limpiar datos existentes: `make clear-db`
2. Sembrar datos de prueba frescos: `make seed-all`
3. Ejecutar tus pruebas

### Agregar Nuevos Seeders

Para agregar un nuevo seeder:

1. Crear un nuevo archivo de seeder en `internal/database/seeders/`
2. Implementar la interfaz `Seeder`:
   ```go
   type MySeeder struct{}
   
   func (s *MySeeder) GetName() string {
       return "MySeeder"
   }
   
   func (s *MySeeder) Seed(db *gorm.DB) error {
       // Tu lógica de seeding aquí
       return nil
   }
   ```
3. Agregarlo al gestor de seeders en `seeder.go`
4. Actualizar documentación

## Detalles de Datos de Muestra

### Usuarios de Prueba
| Nombre de Usuario | Email | Rol | Contraseña |
|-------------------|-------|-----|------------|
| admin | admin@bsmart.com | admin | admin123 |
| client1 | client1@example.com | client | client123 |
| client2 | client2@example.com | client | client123 |
| testuser | test@example.com | client | test123 |

### Categorías de Productos
El sistema incluye 10 categorías diversas que cubren electrónicos, moda, libros, artículos para el hogar, deportes, salud, juguetes, automotriz, alimentos y suministros de oficina.

### Productos de Muestra
20 productos realistas que van desde smartphones y laptops hasta libros y artículos domésticos, con asociaciones de categorías apropiadas y precios variados.

## Mejores Prácticas

1. **Siempre ejecutar migraciones primero** antes de sembrar
2. **Usar `make seed-all`** para configuración inicial de desarrollo
3. **Limpiar datos entre ejecuciones de prueba** para asegurar estado limpio
4. **Verificar logs** para cualquier error o advertencia de seeding
5. **Respaldar datos de producción** antes de ejecutar seeders en entornos de producción

## Solución de Problemas

### Problemas Comunes

**"Falló la conexión a base de datos"**
- Verificar tu configuración `.env`
- Asegurar que PostgreSQL esté ejecutándose
- Verificar credenciales de base de datos

**"La tabla no existe"**
- Ejecutar migraciones primero: `make run` o iniciar el servidor
- Asegurar que todos los modelos estén incluidos en la migración

**"Error de clave duplicada"**
- Esto es normal - los seeders omiten registros existentes
- Usar `make clear-db` si quieres datos frescos

**"Violación de restricción de clave foránea"**
- Asegurar que los seeders se ejecuten en orden correcto (manejado automáticamente)
- Verificar que los registros referenciados existan

Para ayuda adicional, verificar los logs de la aplicación para mensajes de error detallados.

## Comandos de Desarrollo Rápido

```bash
# Configuración completa de desarrollo
make run &           # Iniciar servidor en background
make seed-all        # Sembrar datos de prueba
make test-api        # Ejecutar pruebas de API

# Reiniciar con datos frescos
make clear-db        # Limpiar datos
make seed-all        # Sembrar datos frescos

# Verificar datos sembrados
curl http://localhost:8080/api/v1/products | jq
curl http://localhost:8080/api/v1/categories | jq
```