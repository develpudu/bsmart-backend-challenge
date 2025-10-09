# WebSocket API Documentation

## Overview

The BSmart Backend Challenge provides real-time communication through WebSocket connections. This allows clients to receive instant notifications about product and category changes, user activities, and system messages.

## Connection

### Endpoint
```
ws://localhost:8080/ws
```

### Connection Process
1. Establish WebSocket connection to `/ws`
2. Optionally authenticate using JWT token
3. Start receiving real-time events
4. Send ping messages to maintain connection

### Authentication (Optional)
While WebSocket connections don't require authentication to establish, authenticated users receive additional events and can be tracked by the system.

To authenticate after connection:
```json
{
  "type": "auth",
  "token": "your-jwt-token-here"
}
```

## Message Format

All WebSocket messages follow a consistent JSON format:

```json
{
  "type": "event_type",
  "data": {
    // Event-specific data
  },
  "timestamp": "2024-01-01T00:00:00Z"
}
```

## Event Types

### Product Events

#### product_created
Emitted when a new product is created.

```json
{
  "type": "product_created",
  "data": {
    "id": 1,
    "name": "iPhone 15 Pro",
    "action": "product_created",
    "user_id": 1,
    "username": "admin",
    "timestamp": "2024-01-01T00:00:00Z"
  },
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### product_updated
Emitted when a product is updated.

```json
{
  "type": "product_updated",
  "data": {
    "id": 1,
    "name": "iPhone 15 Pro",
    "action": "product_updated",
    "user_id": 1,
    "username": "admin",
    "timestamp": "2024-01-01T00:00:00Z"
  },
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### product_deleted
Emitted when a product is deleted.

```json
{
  "type": "product_deleted",
  "data": {
    "id": 1,
    "name": "iPhone 15 Pro",
    "action": "product_deleted",
    "user_id": 1,
    "username": "admin",
    "timestamp": "2024-01-01T00:00:00Z"
  },
  "timestamp": "2024-01-01T00:00:00Z"
}
```

### Category Events

#### category_created
Emitted when a new category is created.

```json
{
  "type": "category_created",
  "data": {
    "id": 1,
    "name": "Electronics",
    "action": "category_created",
    "user_id": 1,
    "username": "admin",
    "timestamp": "2024-01-01T00:00:00Z"
  },
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### category_updated
Emitted when a category is updated.

```json
{
  "type": "category_updated",
  "data": {
    "id": 1,
    "name": "Electronics",
    "action": "category_updated",
    "user_id": 1,
    "username": "admin",
    "timestamp": "2024-01-01T00:00:00Z"
  },
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### category_deleted
Emitted when a category is deleted.

```json
{
  "type": "category_deleted",
  "data": {
    "id": 1,
    "name": "Electronics",
    "action": "category_deleted",
    "user_id": 1,
    "username": "admin",
    "timestamp": "2024-01-01T00:00:00Z"
  },
  "timestamp": "2024-01-01T00:00:00Z"
}
```

### User Events (Admin Only)

#### user_connected
Emitted to admin users when a user connects.

```json
{
  "type": "user_connected",
  "data": {
    "user_id": 2,
    "username": "client1",
    "action": "user_connected",
    "message": "User connected"
  },
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### user_disconnected
Emitted to admin users when a user disconnects.

```json
{
  "type": "user_disconnected",
  "data": {
    "user_id": 2,
    "username": "client1",
    "action": "user_disconnected",
    "message": "User disconnected"
  },
  "timestamp": "2024-01-01T00:00:00Z"
}
```

### System Events

#### system_message
Emitted for system-wide announcements.

```json
{
  "type": "system_message",
  "data": {
    "message": "System maintenance scheduled for tonight",
    "data": {
      "maintenance_time": "2024-01-01T02:00:00Z",
      "duration": "2 hours"
    },
    "timestamp": "2024-01-01T00:00:00Z"
  },
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### welcome
Sent to clients upon successful connection.

```json
{
  "type": "welcome",
  "message": "Connected to BSmart Backend Challenge WebSocket",
  "client_id": "client_1234567890abcdef",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

## Client-to-Server Messages

### Ping
Send a ping to test connection and receive a pong response.

**Send:**
```json
{
  "type": "ping"
}
```

**Receive:**
```json
{
  "type": "pong",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

### Authentication
Authenticate the WebSocket connection with a JWT token.

**Send:**
```json
{
  "type": "auth",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

## Connection Management

### Keep-Alive
The server automatically sends ping frames every 54 seconds. Clients should respond with pong frames to maintain the connection.

### Timeouts
- **Read Timeout**: 60 seconds
- **Write Timeout**: 10 seconds
- **Ping Interval**: 54 seconds

### Reconnection
If the connection is lost, clients should implement exponential backoff for reconnection attempts.

## Error Handling

### Connection Errors
- **400 Bad Request**: Invalid upgrade request
- **401 Unauthorized**: Authentication failed (if required)
- **429 Too Many Requests**: Rate limit exceeded

### Message Errors
Invalid messages are logged but don't close the connection. Clients should ensure proper JSON formatting.

## Usage Examples

### JavaScript Client
```javascript
const ws = new WebSocket('ws://localhost:8080/ws');

ws.onopen = function(event) {
    console.log('Connected to WebSocket');
    
    // Optional: Authenticate
    ws.send(JSON.stringify({
        type: 'auth',
        token: 'your-jwt-token'
    }));
};

ws.onmessage = function(event) {
    const message = JSON.parse(event.data);
    console.log('Received:', message);
    
    switch(message.type) {
        case 'product_created':
            handleProductCreated(message.data);
            break;
        case 'product_updated':
            handleProductUpdated(message.data);
            break;
        case 'product_deleted':
            handleProductDeleted(message.data);
            break;
        // Handle other event types...
    }
};

ws.onclose = function(event) {
    console.log('WebSocket connection closed');
    // Implement reconnection logic
};

ws.onerror = function(error) {
    console.error('WebSocket error:', error);
};

// Send ping periodically
setInterval(() => {
    if (ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: 'ping' }));
    }
}, 30000);
```

### Python Client
```python
import asyncio
import websockets
import json

async def client():
    uri = "ws://localhost:8080/ws"
    
    async with websockets.connect(uri) as websocket:
        print("Connected to WebSocket")
        
        # Optional: Authenticate
        await websocket.send(json.dumps({
            "type": "auth",
            "token": "your-jwt-token"
        }))
        
        async for message in websocket:
            data = json.loads(message)
            print(f"Received: {data}")
            
            if data["type"] == "product_created":
                handle_product_created(data["data"])
            elif data["type"] == "product_updated":
                handle_product_updated(data["data"])
            # Handle other event types...

def handle_product_created(data):
    print(f"New product created: {data['name']}")

def handle_product_updated(data):
    print(f"Product updated: {data['name']}")

# Run the client
asyncio.run(client())
```

## Statistics

Get WebSocket connection statistics via REST API:

```http
GET /api/v1/ws/stats
```

Response:
```json
{
  "total_connections": 1250,
  "active_connections": 45,
  "authenticated_users": 12,
  "messages_sent": 5420,
  "last_activity": "2024-01-01T00:00:00Z"
}
```

## Best Practices

1. **Handle Reconnections**: Implement exponential backoff for reconnection attempts
2. **Message Queuing**: Queue messages when connection is lost and replay when reconnected
3. **Authentication**: Authenticate WebSocket connections for user-specific events
4. **Error Handling**: Gracefully handle connection errors and invalid messages
5. **Resource Cleanup**: Properly close connections and clean up event listeners
6. **Rate Limiting**: Respect rate limits to avoid connection termination

## Security Considerations

1. **Origin Validation**: The server validates WebSocket origins in production
2. **Authentication**: Use JWT tokens for authenticated connections
3. **Rate Limiting**: Connections are rate-limited to prevent abuse
4. **Message Validation**: All incoming messages are validated
5. **Connection Limits**: Maximum connections per IP are enforced

## Troubleshooting

### Common Issues

**Connection Refused**
- Ensure the server is running on the correct port
- Check firewall settings
- Verify the WebSocket URL

**Authentication Failed**
- Ensure JWT token is valid and not expired
- Check token format in authentication message

**Connection Drops**
- Implement proper ping/pong handling
- Check network stability
- Implement reconnection logic

**Missing Events**
- Ensure proper event handler registration
- Check WebSocket connection status
- Verify authentication for user-specific events