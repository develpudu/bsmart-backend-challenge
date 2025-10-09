# Documentación de API WebSocket

## Resumen

El BSmart Backend Challenge proporciona comunicación en tiempo real a través de conexiones WebSocket. Esto permite a los clientes recibir notificaciones instantáneas sobre cambios de productos y categorías, actividades de usuarios y mensajes del sistema.

## Conexión

### Endpoint
```
ws://localhost:8080/ws
```

### Proceso de Conexión
1. Establecer conexión WebSocket a `/ws`
2. Opcionalmente autenticarse usando token JWT
3. Comenzar a recibir eventos en tiempo real
4. Enviar mensajes ping para mantener la conexión

### Autenticación (Opcional)
Aunque las conexiones WebSocket no requieren autenticación para establecerse, los usuarios autenticados reciben eventos adicionales y pueden ser rastreados por el sistema.

Para autenticarse después de la conexión:
```json
{
  "type": "auth",
  "token": "tu-jwt-token-aquí"
}
```

## Formato de Mensajes

Todos los mensajes WebSocket siguen un formato JSON consistente:

```json
{
  "type": "tipo_de_evento",
  "data": {
    // Datos específicos del evento
  },
  "timestamp": "2025-01-01T00:00:00Z"
}
```

## Tipos de Eventos

### Eventos de Productos

#### product_created
Emitido cuando se crea un nuevo producto.

```json
{
  "type": "product_created",
  "data": {
    "id": 1,
    "name": "iPhone 15 Pro",
    "action": "product_created",
    "user_id": 1,
    "username": "admin",
    "timestamp": "2025-01-01T00:00:00Z"
  },
  "timestamp": "2025-01-01T00:00:00Z"
}
```

#### product_updated
Emitido cuando se actualiza un producto.

```json
{
  "type": "product_updated",
  "data": {
    "id": 1,
    "name": "iPhone 15 Pro",
    "action": "product_updated",
    "user_id": 1,
    "username": "admin",
    "timestamp": "2025-01-01T00:00:00Z"
  },
  "timestamp": "2025-01-01T00:00:00Z"
}
```

#### product_deleted
Emitido cuando se elimina un producto.

```json
{
  "type": "product_deleted",
  "data": {
    "id": 1,
    "name": "iPhone 15 Pro",
    "action": "product_deleted",
    "user_id": 1,
    "username": "admin",
    "timestamp": "2025-01-01T00:00:00Z"
  },
  "timestamp": "2025-01-01T00:00:00Z"
}
```

### Eventos de Categorías

#### category_created
Emitido cuando se crea una nueva categoría.

```json
{
  "type": "category_created",
  "data": {
    "id": 1,
    "name": "Electrónicos",
    "action": "category_created",
    "user_id": 1,
    "username": "admin",
    "timestamp": "2025-01-01T00:00:00Z"
  },
  "timestamp": "2025-01-01T00:00:00Z"
}
```

#### category_updated
Emitido cuando se actualiza una categoría.

```json
{
  "type": "category_updated",
  "data": {
    "id": 1,
    "name": "Electrónicos",
    "action": "category_updated",
    "user_id": 1,
    "username": "admin",
    "timestamp": "2025-01-01T00:00:00Z"
  },
  "timestamp": "2025-01-01T00:00:00Z"
}
```

#### category_deleted
Emitido cuando se elimina una categoría.

```json
{
  "type": "category_deleted",
  "data": {
    "id": 1,
    "name": "Electrónicos",
    "action": "category_deleted",
    "user_id": 1,
    "username": "admin",
    "timestamp": "2025-01-01T00:00:00Z"
  },
  "timestamp": "2025-01-01T00:00:00Z"
}
```

### Eventos de Usuario (Solo Admin)

#### user_connected
Emitido a usuarios admin cuando un usuario se conecta.

```json
{
  "type": "user_connected",
  "data": {
    "user_id": 2,
    "username": "client1",
    "action": "user_connected",
    "message": "Usuario conectado"
  },
  "timestamp": "2025-01-01T00:00:00Z"
}
```

#### user_disconnected
Emitido a usuarios admin cuando un usuario se desconecta.

```json
{
  "type": "user_disconnected",
  "data": {
    "user_id": 2,
    "username": "client1",
    "action": "user_disconnected",
    "message": "Usuario desconectado"
  },
  "timestamp": "2025-01-01T00:00:00Z"
}
```

### Eventos del Sistema

#### system_message
Emitido para anuncios de todo el sistema.

```json
{
  "type": "system_message",
  "data": {
    "message": "Mantenimiento del sistema programado para esta noche",
    "data": {
      "maintenance_time": "2025-01-01T02:00:00Z",
      "duration": "2 horas"
    },
    "timestamp": "2025-01-01T00:00:00Z"
  },
  "timestamp": "2025-01-01T00:00:00Z"
}
```

#### welcome
Enviado a clientes al conectarse exitosamente.

```json
{
  "type": "welcome",
  "message": "Conectado al WebSocket del BSmart Backend Challenge",
  "client_id": "client_1234567890abcdef",
  "timestamp": "2025-01-01T00:00:00Z"
}
```

## Mensajes de Cliente a Servidor

### Ping
Enviar un ping para probar la conexión y recibir una respuesta pong.

**Enviar:**
```json
{
  "type": "ping"
}
```

**Recibir:**
```json
{
  "type": "pong",
  "timestamp": "2025-01-01T00:00:00Z"
}
```

### Autenticación
Autenticar la conexión WebSocket con un token JWT.

**Enviar:**
```json
{
  "type": "auth",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

## Gestión de Conexiones

### Keep-Alive
El servidor envía automáticamente frames ping cada 54 segundos. Los clientes deben responder con frames pong para mantener la conexión.

### Timeouts
- **Timeout de Lectura**: 60 segundos
- **Timeout de Escritura**: 10 segundos
- **Intervalo de Ping**: 54 segundos

### Reconexión
Si se pierde la conexión, los clientes deben implementar backoff exponencial para intentos de reconexión.

## Manejo de Errores

### Errores de Conexión
- **400 Bad Request**: Solicitud de upgrade inválida
- **401 Unauthorized**: Falló la autenticación (si es requerida)
- **429 Too Many Requests**: Límite de velocidad excedido

### Errores de Mensajes
Los mensajes inválidos se registran pero no cierran la conexión. Los clientes deben asegurar el formato JSON apropiado.

## Ejemplos de Uso

### Cliente JavaScript
```javascript
const ws = new WebSocket('ws://localhost:8080/ws');

ws.onopen = function(event) {
    console.log('Conectado al WebSocket');
    
    // Opcional: Autenticarse
    ws.send(JSON.stringify({
        type: 'auth',
        token: 'tu-jwt-token'
    }));
};

ws.onmessage = function(event) {
    const message = JSON.parse(event.data);
    console.log('Recibido:', message);
    
    switch(message.type) {
        case 'product_created':
            manejarProductoCreado(message.data);
            break;
        case 'product_updated':
            manejarProductoActualizado(message.data);
            break;
        case 'product_deleted':
            manejarProductoEliminado(message.data);
            break;
        // Manejar otros tipos de eventos...
    }
};

ws.onclose = function(event) {
    console.log('Conexión WebSocket cerrada');
    // Implementar lógica de reconexión
};

ws.onerror = function(error) {
    console.error('Error WebSocket:', error);
};

// Enviar ping periódicamente
setInterval(() => {
    if (ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: 'ping' }));
    }
}, 30000);
```

### Cliente Python
```python
import asyncio
import websockets
import json

async def cliente():
    uri = "ws://localhost:8080/ws"
    
    async with websockets.connect(uri) as websocket:
        print("Conectado al WebSocket")
        
        # Opcional: Autenticarse
        await websocket.send(json.dumps({
            "type": "auth",
            "token": "tu-jwt-token"
        }))
        
        async for message in websocket:
            data = json.loads(message)
            print(f"Recibido: {data}")
            
            if data["type"] == "product_created":
                manejar_producto_creado(data["data"])
            elif data["type"] == "product_updated":
                manejar_producto_actualizado(data["data"])
            # Manejar otros tipos de eventos...

def manejar_producto_creado(data):
    print(f"Nuevo producto creado: {data['name']}")

def manejar_producto_actualizado(data):
    print(f"Producto actualizado: {data['name']}")

# Ejecutar el cliente
asyncio.run(cliente())
```

### Cliente React (Hooks)
```javascript
import { useState, useEffect, useRef } from 'react';

function useWebSocket(url, token = null) {
    const [messages, setMessages] = useState([]);
    const [connectionStatus, setConnectionStatus] = useState('Desconectado');
    const ws = useRef(null);

    useEffect(() => {
        ws.current = new WebSocket(url);
        
        ws.current.onopen = () => {
            setConnectionStatus('Conectado');
            
            // Autenticarse si se proporciona token
            if (token) {
                ws.current.send(JSON.stringify({
                    type: 'auth',
                    token: token
                }));
            }
        };

        ws.current.onmessage = (event) => {
            const message = JSON.parse(event.data);
            setMessages(prev => [...prev, message]);
        };

        ws.current.onclose = () => {
            setConnectionStatus('Desconectado');
        };

        ws.current.onerror = (error) => {
            console.error('Error WebSocket:', error);
            setConnectionStatus('Error');
        };

        return () => {
            ws.current.close();
        };
    }, [url, token]);

    const sendMessage = (message) => {
        if (ws.current.readyState === WebSocket.OPEN) {
            ws.current.send(JSON.stringify(message));
        }
    };

    return { messages, connectionStatus, sendMessage };
}

// Uso en componente
function ProductDashboard() {
    const { messages, connectionStatus, sendMessage } = useWebSocket(
        'ws://localhost:8080/ws',
        localStorage.getItem('jwt_token')
    );

    useEffect(() => {
        messages.forEach(message => {
            if (message.type === 'product_created') {
                console.log('Nuevo producto:', message.data);
                // Actualizar estado de productos
            }
        });
    }, [messages]);

    return (
        <div>
            <p>Estado: {connectionStatus}</p>
            {/* Renderizar productos y manejar eventos */}
        </div>
    );
}
```

## Estadísticas

Obtener estadísticas de conexiones WebSocket vía API REST:

```http
GET /api/v1/ws/stats
```

Respuesta:
```json
{
  "total_connections": 1250,
  "active_connections": 45,
  "authenticated_users": 12,
  "messages_sent": 5420,
  "last_activity": "2025-01-01T00:00:00Z"
}
```

## Mejores Prácticas

1. **Manejar Reconexiones**: Implementar backoff exponencial para intentos de reconexión
2. **Cola de Mensajes**: Encolar mensajes cuando se pierde la conexión y reproducir al reconectar
3. **Autenticación**: Autenticar conexiones WebSocket para eventos específicos de usuario
4. **Manejo de Errores**: Manejar elegantemente errores de conexión y mensajes inválidos
5. **Limpieza de Recursos**: Cerrar apropiadamente conexiones y limpiar event listeners
6. **Limitación de Velocidad**: Respetar límites de velocidad para evitar terminación de conexión

## Consideraciones de Seguridad

1. **Validación de Origen**: El servidor valida orígenes WebSocket en producción
2. **Autenticación**: Usar tokens JWT para conexiones autenticadas
3. **Limitación de Velocidad**: Las conexiones tienen límite de velocidad para prevenir abuso
4. **Validación de Mensajes**: Todos los mensajes entrantes son validados
5. **Límites de Conexión**: Se aplican conexiones máximas por IP

## Solución de Problemas

### Problemas Comunes

**Conexión Rechazada**
- Asegurar que el servidor esté ejecutándose en el puerto correcto
- Verificar configuraciones de firewall
- Verificar la URL del WebSocket

**Falló la Autenticación**
- Asegurar que el token JWT sea válido y no haya expirado
- Verificar formato del token en mensaje de autenticación

**Caídas de Conexión**
- Implementar manejo apropiado de ping/pong
- Verificar estabilidad de red
- Implementar lógica de reconexión

**Eventos Faltantes**
- Asegurar registro apropiado de manejadores de eventos
- Verificar estado de conexión WebSocket
- Verificar autenticación para eventos específicos de usuario

## Pruebas de WebSocket

### Usando wscat (Herramienta CLI)
```bash
# Instalar wscat
npm install -g wscat

# Conectar al WebSocket
wscat -c ws://localhost:8080/ws

# Enviar ping
> {"type":"ping"}

# Autenticarse
> {"type":"auth","token":"tu-jwt-token"}
```

### Usando Script de Prueba
```bash
# Ejecutar pruebas de WebSocket
./scripts/test-api.sh websocket

# O usar make
make test-api
```

### Monitoreo en Tiempo Real
```bash
# Ver estadísticas de WebSocket
curl http://localhost:8080/api/v1/ws/stats | jq

# Monitorear logs del servidor
tail -f logs/app.log | grep websocket
```