## OBJETIVO

Crear una API RESTful y un sistema de comunicación en tiempo real utilizando WebSockets para la gestión de productos y categorías, demostrando buenas prácticas de desarrollo backend y manejo de datos en tiempo real.

## DESAFÍOS

 - Diseñar y crear los modelos y tablas en golang y postgresSQL
 - Implementar WebSockets para actualizaciones en tiempo real
 - Establecer relaciones entre modelos y optimizar consultas
 - Implementar autenticación y autorización
 - Documentar APIs y WebSocket de manera efectiva

## REQUERIMIENTOS TÉCNICOS

### **Modelos y Base de Datos:**

- Crear los modelos y tablas:
 	- Products (id, name, description, price, stock, created_at, updated_at)
  	- Product_Category (product_id, category_id)
	- Categories (id, name, description, created_at, updated_at) o Product_history (id, product_id, price, stock, changed_at)
- Implementar relaciones entre modelos

- Crear seeders para datos de prueba

### **API REST:**

 - Implementar los siguientes endpoints:

	- GET /api/products - Lista paginada de productos
	- GET /api/products/{id} - Detalle de producto
	- POST /api/products - Crear producto
	- PUT /api/products/{id} - Actualizar producto
	- DELETE /api/products/{id} - Eliminar producto
	- GET /api/products/{id}/history?start={date}\&end={date} – Historial del  producto
	- GET /api/categories - Lista de categorías
	- POST /api/categories - Crear categoría
	- PUT /api/categories/{id} - Actualizar categoría
	- DELETE /api/categories/{id} - Eliminar categoría
	- GET /api/search?{product/category}&\[params\] – Buscar productos o categorías
		- Implementar filtros, ordenamiento, paginación y busqueda
		- Incluir validación de datos y manejo de errores

### **WebSockets:**

 - Implementar un sistema de WebSockets
 - Implementar un sistema de WebSockets para emitir eventos en  tiempo real:
	- Creación de nuevos productos/categorias
	- Actualizaciones de productos/categorias
	- Eliminación de productos/categorias

### **Autenticación y Autorización:**

 - Implementar autenticación JWT
 - Crear roles básicos (admin, client, etc)
 - Proteger rutas según roles

### **Documentación:**

 - Documentar API y WebSocket
 - Crear README.md con:
	- Instrucciones de instalación
	- Configuración del entorno
	- Documentación de WebSockets
	- Ejemplos de uso

## ENTREGA

- Código fuente en GitHub con:
	- Estructura clara de directorios
	- Commits significativos
	- README.md completo
	- .env.example con configuración necesaria

- Documentación adicional:

	- Diagramas de base de datos

	- Decisiones de diseño

	- Instrucciones de deployment

- (Opcional) Deploy de demostración

## **CRITERIOS DE EVALUACIÓN:**
- Calidad y organización del código
- Implementación correcta de WebSockets
- Optimización y rendimiento
- Documentación clara y completa
- Manejo de errores y validaciones
- Seguridad y buenas prácticas
