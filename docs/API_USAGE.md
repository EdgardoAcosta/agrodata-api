# API Request Flow Guide

This guide explains how to interact with the Agrodata API, including authentication and making requests to protected endpoints.

## Prerequisites

- API running on `http://localhost:8883` (or your configured `APP_PORT`)
- A tool to make HTTP requests (`curl`, Postman, or similar)
- Valid user credentials (or register a new account)

## Complete Request Flow

### Step 1: Register a New User (First Time Only)

Register a new user account to get started.

**Endpoint:** `POST /auth/register`

**Request:**

```bash
curl -X POST http://localhost:8883/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john",
    "email": "john@example.com",
    "password": "password123"
  }'
```

**Response (201 Created):**

```json
{
  "data": {
    "id": 1,
    "username": "john",
    "email": "john@example.com",
    "created_at": "2025-12-11T10:00:00Z",
    "updated_at": "2025-12-11T10:00:00Z"
  }
}
```

**Error Response (400 Bad Request):**

```json
{
  "error": "username already taken"
}
```

**Validation Rules:**

- Username: required, 3-50 characters
- Email: required, valid email format
- Password: required, minimum 6 characters

### Step 2: Login to Obtain JWT Token

Login with your credentials to receive a JWT access token.

**Endpoint:** `POST /auth/login`

**Request:**

```bash
curl -X POST http://localhost:8883/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john",
    "password": "password123"
  }'
```

**Response (200 OK):**

```json
{
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJ1c2VybmFtZSI6ImpvaG4iLCJzdWIiOiIxIiwiZXhwIjoxNzM0MDEyMDAwLCJpYXQiOjE3MzM5MjU2MDB9.signature",
    "user": {
      "id": 1,
      "username": "john",
      "email": "john@example.com",
      "created_at": "2025-12-11T10:00:00Z",
      "updated_at": "2025-12-11T10:00:00Z"
    }
  }
}
```

**Error Response (401 Unauthorized):**

```json
{
  "error": "invalid credentials"
}
```

**Important:** Save the token value - you'll need it for all subsequent requests to protected endpoints.

### Step 3: Access Protected Endpoints

Use the JWT token to access CMS and warehouse endpoints.

**Authorization Header Format:**

```
Authorization: Bearer <your_token_here>
```

#### Example: Get Categories

**Endpoint:** `GET /cms/categories`

**Request:**

```bash
curl http://localhost:8883/cms/categories \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

**Response (200 OK):**

```json
{
  "data": [
    {
      "id": 1,
      "name": "Electronics",
      "description": "Electronic products"
    }
  ]
}
```

**Error Response (401 Unauthorized):**

```json
{
  "error": "missing authorization header"
}
```

or

```json
{
  "error": "invalid or expired token"
}
```

or

```json
{
  "error": "token has been revoked"
}
```

#### Example: Get Products

**Endpoint:** `GET /cms/products`

**Request:**

```bash
curl http://localhost:8883/cms/products \
  -H "Authorization: Bearer YOUR_TOKEN"
```

#### Example: Get Inventory

**Endpoint:** `GET /warehouse/inventory`

**Request:**

```bash
curl http://localhost:8883/warehouse/inventory \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### Step 4: Check Current User Profile (Optional)

Verify your authentication and get current user information.

**Endpoint:** `GET /auth/me`

**Request:**

```bash
curl http://localhost:8883/auth/me \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Response (200 OK):**

```json
{
  "data": {
    "id": 1,
    "username": "john",
    "email": "john@example.com",
    "created_at": "2025-12-11T10:00:00Z",
    "updated_at": "2025-12-11T10:00:00Z"
  }
}
```

### Step 5: Logout (When Done)

Invalidate your token by logging out.

**Endpoint:** `POST /auth/logout`

**Request:**

```bash
curl -X POST http://localhost:8883/auth/logout \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Response (200 OK):**

```json
{
  "message": "successfully logged out"
}
```

**After logout:**

- The token is immediately blacklisted
- Any subsequent requests with this token will be rejected
- You must login again to get a new token

## Endpoint Summary

### Public Endpoints (No Authentication Required)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| POST | `/auth/register` | Register new user |
| POST | `/auth/login` | Login and get token |

### Protected Endpoints (Authentication Required)

| Method | Endpoint | Description | Domain |
|--------|----------|-------------|---------|
| GET | `/auth/me` | Get current user | Auth |
| POST | `/auth/logout` | Logout and revoke token | Auth |
| GET | `/cms/categories` | List categories | CMS |
| POST | `/cms/categories` | Create category | CMS |
| GET | `/cms/categories/:id` | Get category | CMS |
| PUT | `/cms/categories/:id` | Update category | CMS |
| DELETE | `/cms/categories/:id` | Delete category | CMS |
| GET | `/cms/products` | List products | CMS |
| POST | `/cms/products` | Create product | CMS |
| GET | `/cms/products/:id` | Get product | CMS |
| PUT | `/cms/products/:id` | Update product | CMS |
| DELETE | `/cms/products/:id` | Delete product | CMS |
| GET | `/warehouse/inventory` | List inventory | Warehouse |
| POST | `/warehouse/inventory` | Create inventory | Warehouse |
| GET | `/warehouse/cycles` | List cycle counts | Warehouse |
| POST | `/warehouse/cycles` | Create cycle count | Warehouse |

## Quick Testing

### Using the Test Script

The project includes a test script that demonstrates the complete flow:

```bash
# Make script executable
chmod +x scripts/test_auth.sh

# Run the test
./scripts/test_auth.sh
```

The script will:

1. Register a new user
2. Login and get token
3. Test protected endpoints without token (should fail)
4. Test protected endpoints with token (should succeed)
5. Get current user info
6. Logout
7. Test token after logout (should fail)

### Manual Testing with Environment Variable

For easier testing, save your token in an environment variable:

```bash
# Login and extract token
TOKEN=$(curl -s -X POST http://localhost:8883/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"john","password":"password123"}' \
  | jq -r '.data.token')

# Use the token
curl http://localhost:8883/cms/categories \
  -H "Authorization: Bearer $TOKEN"

# When done
curl -X POST http://localhost:8883/auth/logout \
  -H "Authorization: Bearer $TOKEN"
```

## Common Issues and Solutions

### 401 Unauthorized: "missing authorization header"

**Solution:** Include the `Authorization` header with your request:

```bash
-H "Authorization: Bearer YOUR_TOKEN"
```

### 401 Unauthorized: "invalid authorization header format"

**Solution:** Ensure the header format is correct: `Bearer <token>` (with space after "Bearer")

### 401 Unauthorized: "invalid or expired token"

**Causes:**

- Token has expired (default TTL: 24 hours)
- Token signature is invalid
- Token was generated with a different JWT_SECRET

**Solution:** Login again to get a new token

### 401 Unauthorized: "token has been revoked"

**Cause:** Token was logged out
**Solution:** Login again to get a new token

### 400 Bad Request: "username already taken"

**Solution:** Use a different username or login with existing credentials

### Connection refused

**Solution:** Ensure the API server is running:

```bash
make run
# or
./tmp/bin/agrodata-api
```

## Token Lifecycle

```
┌─────────────┐
│   Register  │ (First time only)
└──────┬──────┘
       │
       ▼
┌─────────────┐
│    Login    │ ──────────► Get JWT Token
└──────┬──────┘              (Valid for 24h)
       │                            │
       │                            │
       ▼                            ▼
┌─────────────┐            ┌──────────────┐
│ Use Token   │◄───────────┤ Make Requests│
│ in Headers  │            │  to Protected│
└──────┬──────┘            │  Endpoints   │
       │                   └──────────────┘
       │
       ▼
┌─────────────┐
│   Logout    │ ──────────► Token Blacklisted
└──────┬──────┘              (Immediately Invalid)
       │
       ▼
    Login Again
```

## Best Practices

1. **Secure Token Storage**
   - Never commit tokens to version control
   - Don't log tokens in application logs
   - Store securely in environment variables or secure storage

2. **Token Expiration**
   - Tokens expire after 24 hours (configurable via `JWT_TTL`)
   - Implement token refresh logic in client applications
   - Handle 401 errors by redirecting to login

3. **Logout**
   - Always logout when session is complete
   - Clear stored tokens from client after logout
   - Handle logout on client-side session timeout

4. **Error Handling**
   - Check HTTP status codes
   - Parse error messages for user feedback
   - Implement retry logic for network failures
   - Don't expose sensitive error details to end users

5. **HTTPS in Production**
   - Always use HTTPS in production
   - Tokens transmitted over HTTP can be intercepted
   - Configure proper SSL/TLS certificates

## Integration Examples

### JavaScript/Fetch

```javascript
// Login
const loginResponse = await fetch('http://localhost:8883/auth/login', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    username: 'john',
    password: 'password123'
  })
});

const { data } = await loginResponse.json();
const token = data.token;

// Make authenticated request
const categoriesResponse = await fetch('http://localhost:8883/cms/categories', {
  headers: { 'Authorization': `Bearer ${token}` }
});

const categories = await categoriesResponse.json();
```

### Python/Requests

```python
import requests

# Login
response = requests.post('http://localhost:8883/auth/login', json={
    'username': 'john',
    'password': 'password123'
})
token = response.json()['data']['token']

# Make authenticated request
headers = {'Authorization': f'Bearer {token}'}
categories = requests.get('http://localhost:8883/cms/categories', headers=headers)
print(categories.json())
```

### Go

```go
// Login
loginBody := map[string]string{"username": "john", "password": "password123"}
jsonBody, _ := json.Marshal(loginBody)
resp, _ := http.Post("http://localhost:8883/auth/login", "application/json", bytes.NewBuffer(jsonBody))

var result map[string]interface{}
json.NewDecoder(resp.Body).Decode(&result)
token := result["data"].(map[string]interface{})["token"].(string)

// Make authenticated request
req, _ := http.NewRequest("GET", "http://localhost:8883/cms/categories", nil)
req.Header.Set("Authorization", "Bearer "+token)
client := &http.Client{}
resp, _ = client.Do(req)
```

## See Also

- [AUTHENTICATION.md](AUTHENTICATION.md) - Detailed authentication system documentation
- [CHANGELOG.md](../CHANGELOG.md) - Version history and changes
- [README.md](../README.md) - Project overview and setup
