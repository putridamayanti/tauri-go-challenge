# User Service Documentation

This document describes the REST API and Socket.IO events provided by the Go + Gin + Socket.IO backend.  
It also explains how the realtime flow works with Tauri + Vue frontend.

---

# Case

- *User Feature*: Use Socket.io
- *Playlist Feature*: Use REST API
- Both Socket.io and Rest Api available in the backend Go.

---

## REST API

### Base URL
```
http://localhost:8000
```

### Endpoints

#### 1. Get all users
**Request**
```
GET /users
```
**Response**
```json
[
  {
    "id": "64cdef...",
    "name": "Alice",
    "email": "alice@example.com",
    "createdAt": "2025-08-31T12:00:00Z"
  }
]
```

---

#### 2. Create user
**Request**
```
POST /users
Content-Type: application/json
```
```json
{
  "name": "Alice",
  "email": "alice@example.com"
}
```

**Response**
```json
{
  "id": "64cdef...",
  "name": "Alice",
  "email": "alice@example.com",
  "createdAt": "2025-08-31T12:00:00Z"
}
```

---

#### 3. Update user
**Request**
```
PATCH /users/:id
Content-Type: application/json
```
```json
{
  "name": "Alice Updated",
  "email": "alice.updated@example.com"
}
```

**Response**
```json
{
  "id": "64cdef...",
  "name": "Alice Updated",
  "email": "alice.updated@example.com",
  "createdAt": "2025-08-31T12:00:00Z"
}
```

---

#### 4. Delete user
**Request**
```
DELETE /users/:id
```

**Response**
```json
"Success"
```

---

## Socket.IO API

### Connection
Frontend connects with:
```js
const socket = io("http://localhost:8000", {
  path: "/socket.io",
  transports: ["websocket"]
});
```

### Events

#### 1. user:list
```js
socket.emit("user:list", (res) => {
  console.log("users:", JSON.parse(res));
});
```
- **Server Behavior**
    - Fetch all users from MongoDB.
    - Return JSON array of users as ACK.

---

#### 2. user:create
```js
socket.emit("user:create", JSON.stringify({ name: "Alice", email: "alice@example.com" }), (res, err) => {
  console.log("created:", res, "err:", err);
});
```
- **Server Behavior**
    - Insert user into MongoDB.
    - Acknowledge created user in callback.
    - Broadcast event `user:created` with the new user to all connected clients.

---

#### 3. user:update
```js
socket.emit("user:update", JSON.stringify({ id: userId, name: "Bob" }), (res, err) => {
  console.log("updated:", res, "err:", err);
});
```
- **Server Behavior**
    - Update user in MongoDB.
    - Acknowledge updated user in callback.
    - Broadcast `user:updated` to all clients.

---

#### 4. user:delete
```js
socket.emit("user:delete", userId, (res, err) => {
  console.log("deleted:", res, "err:", err);
});
```
- **Server Behavior**
    - Delete user from MongoDB.
    - Acknowledge deleted user in callback.
    - Broadcast `user:deleted` with deleted user object to all clients.

---

## Note

- Currently, go package for Socket.io only available for Socket.io v2 while the updated Socket.io is v3 or v4(beta)
