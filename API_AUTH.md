# Authentication API Documentation

## 🔐 Authentication Endpoints

### Sign Up (Register New User)

**Endpoint:** `POST /api/v1/auth/signup`

**Public:** ✅ No authentication required

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "securepassword123"
}
```

**Response (201 Created):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "uuid-here",
    "email": "user@example.com",
    "created_at": "2025-11-11T00:00:00Z"
  },
  "expires_in": 3600
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "securepassword123"
  }'
```

---

### Login

**Endpoint:** `POST /api/v1/auth/login`

**Public:** ✅ No authentication required

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "securepassword123"
}
```

**Response (200 OK):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "refresh-token-here",
  "user": {
    "id": "uuid-here",
    "email": "user@example.com"
  },
  "expires_in": 3600
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "securepassword123"
  }'
```

---

### Logout

**Endpoint:** `POST /api/v1/auth/logout`

**Protected:** 🔒 Requires authentication

**Headers:**
```
Authorization: Bearer <your-access-token>
```

**Response (200 OK):**
```json
{
  "message": "Logged out successfully"
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/logout \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

### Refresh Token

**Endpoint:** `POST /api/v1/auth/refresh`

**Public:** ✅ No authentication required

**Request Body:**
```json
{
  "refresh_token": "your-refresh-token"
}
```

**Response (200 OK):**
```json
{
  "access_token": "new-access-token",
  "refresh_token": "new-refresh-token",
  "user": {
    "id": "uuid-here",
    "email": "user@example.com"
  },
  "expires_in": 3600
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "your-refresh-token"
  }'
```

---

### Get Profile

**Endpoint:** `GET /api/v1/auth/profile`

**Protected:** 🔒 Requires authentication

**Headers:**
```
Authorization: Bearer <your-access-token>
```

**Response (200 OK):**
```json
{
  "id": "uuid-here",
  "email": "user@example.com"
}
```

**cURL Example:**
```bash
curl http://localhost:8080/api/v1/auth/profile \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

## 👥 User Endpoints (All Protected)

All user endpoints now require authentication. Include the `Authorization` header with your access token.

### Create User

**Endpoint:** `POST /api/v1/users`

**Protected:** 🔒 Requires authentication

**Headers:**
```
Authorization: Bearer <your-access-token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "email": "newuser@example.com",
  "name": "New User"
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{
    "email": "newuser@example.com",
    "name": "New User"
  }'
```

---

### List Users

**Endpoint:** `GET /api/v1/users`

**Protected:** 🔒 Requires authentication

**Headers:**
```
Authorization: Bearer <your-access-token>
```

**cURL Example:**
```bash
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

### Get User by ID

**Endpoint:** `GET /api/v1/users/:id`

**Protected:** 🔒 Requires authentication

**cURL Example:**
```bash
curl http://localhost:8080/api/v1/users/{user-id} \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

### Update User

**Endpoint:** `PUT /api/v1/users/:id`

**Protected:** 🔒 Requires authentication

**cURL Example:**
```bash
curl -X PUT http://localhost:8080/api/v1/users/{user-id} \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Name"
  }'
```

---

### Delete User

**Endpoint:** `DELETE /api/v1/users/:id`

**Protected:** 🔒 Requires authentication

**cURL Example:**
```bash
curl -X DELETE http://localhost:8080/api/v1/users/{user-id} \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

## 🔄 Authentication Flow

### 1. Sign Up or Login
```bash
# Sign up
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "pass123"}'

# Save the access_token from response
```

### 2. Use Token for Protected Endpoints
```bash
# Use the token in Authorization header
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

### 3. Refresh Token When Expired
```bash
# When access_token expires, use refresh_token
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "YOUR_REFRESH_TOKEN"}'
```

---

## 🚨 Error Responses

### 401 Unauthorized (No Token)
```json
{
  "error": "Authorization header required"
}
```

### 401 Unauthorized (Invalid Token)
```json
{
  "error": "Invalid or expired token"
}
```

### 403 Forbidden (Insufficient Permissions)
```json
{
  "error": "Insufficient permissions"
}
```

---

## 💡 Testing Tips

### Save Token to Variable (Bash)
```bash
# Login and save token
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "pass123"}' \
  | jq -r '.access_token')

# Use token
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer $TOKEN"
```

### Using Postman/Thunder Client
1. Create a login request
2. Save the `access_token` from response to environment variable
3. Use `{{access_token}}` in Authorization header for other requests

---

## 🔐 Security Notes

- ✅ All user endpoints are now protected
- ✅ JWT tokens expire after 1 hour (3600 seconds)
- ✅ Use refresh tokens to get new access tokens
- ✅ Tokens are validated on every request to protected endpoints
- ⚠️ Always use HTTPS in production
- ⚠️ Never commit `.env` file with real credentials
