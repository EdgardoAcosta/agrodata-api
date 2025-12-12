# Authentication & Logout System

## Overview

The API implements JWT-based authentication with token blacklisting for secure logout functionality. The system uses an abstraction layer for caching, allowing you to switch between in-memory (development) and Redis (production) without code changes.

## Architecture

### Components

1. **Auth Service** (`internal/auth/service.go`)
   - User registration with bcrypt password hashing
   - Login with JWT token generation
   - Token validation with blacklist checking
   - Logout with token revocation

2. **Cache Layer** (`internal/cache/`)
   - Interface-based abstraction
   - In-memory implementation for development
   - Redis implementation for production
   - Extensible for future storage backends (DB, etc.)

3. **Middleware** (`internal/auth/middleware.go`)
   - JWT token extraction and validation
   - User context injection
   - Blacklist verification

## Configuration

### Environment Variables

```bash
# Cache Configuration
CACHE_DRIVER=memory       # Options: memory, redis
REDIS_ADDR=localhost:6379 # Redis server address
REDIS_PASSWORD=           # Redis password (if required)
REDIS_DB=0               # Redis database number

# JWT Configuration
JWT_SECRET=your-secret-key
JWT_TTL=24h              # Token expiration time
```

### Development Setup (In-Memory)

```bash
export CACHE_DRIVER=memory
```

No additional services required. Tokens are stored in application memory.
**Note**: Blacklist is cleared on application restart.

### Production Setup (Redis)

```bash
export CACHE_DRIVER=redis
export REDIS_ADDR=your-redis-host:6379
export REDIS_PASSWORD=your-redis-password
export REDIS_DB=0
```

Requires Redis server. Blacklist persists across application restarts.

## API Endpoints

### Public Endpoints

#### Register User

```http
POST /auth/register
Content-Type: application/json

{
  "username": "john",
  "email": "john@example.com",
  "password": "password123"
}
```

**Response**:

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

#### Login

```http
POST /auth/login
Content-Type: application/json

{
  "username": "john",
  "password": "password123"
}
```

**Response**:

```json
{
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "john",
      "email": "john@example.com"
    }
  }
}
```

### Protected Endpoints (Require Authentication)

#### Logout

```http
POST /auth/logout
Authorization: Bearer <token>
```

**Response**:

```json
{
  "message": "successfully logged out"
}
```

#### Get Current User

```http
GET /auth/me
Authorization: Bearer <token>
```

**Response**:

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

## How Logout Works

### Token Blacklisting

1. **User logs out**: Sends POST request to `/auth/logout` with Bearer token
2. **Token extraction**: System extracts token from Authorization header
3. **Expiration calculation**: Parses JWT to determine remaining TTL
4. **Blacklist addition**: Stores token in cache with key `blacklist:<token>`
5. **Auto-expiration**: Cache entry expires when token would naturally expire

### Validation Flow

1. Request hits protected endpoint
2. Middleware extracts token
3. JWT signature validated
4. Token checked against blacklist cache
5. If blacklisted → reject with 401
6. If valid → allow and inject user context

## Cache Implementations

### In-Memory Cache

- **Pros**: Fast, no dependencies, simple setup
- **Cons**: Lost on restart, not suitable for multi-instance deployments
- **Use case**: Development, single-server testing

### Redis Cache

- **Pros**: Persistent, scalable, supports distributed systems
- **Cons**: Requires Redis server, network latency
- **Use case**: Production, multi-instance deployments

### Future: Database Cache

You can implement database-backed caching by creating a new file:

```go
// internal/cache/database.go
type DatabaseCache struct {
    db *gorm.DB
}

func (dc *DatabaseCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
    // Implementation
}
// ... implement other Cache interface methods
```

Then update `factory.go` to support `database` driver.

## Security Best Practices

1. **Use strong JWT secrets** in production (32+ random characters)
2. **Keep token TTL short** (15-30 minutes for access tokens)
3. **Use HTTPS** in production to protect tokens in transit
4. **Rotate secrets** periodically
5. **Monitor failed login attempts** for brute force attacks
6. **Use Redis** in production for reliable blacklist persistence

## Testing

Run the test script to verify authentication flow:

```bash
./scripts/test_auth.sh
```

This tests:

- User registration
- Login
- Protected endpoint access
- Current user retrieval
- Logout functionality
- Post-logout token rejection

## Monitoring

### Key Metrics to Track

- Failed login attempts per IP
- Active tokens count
- Blacklist cache size
- Token validation latency
- Cache hit/miss ratio

### Redis Monitoring

```bash
# Check blacklisted tokens count
redis-cli KEYS "blacklist:*" | wc -l

# Check specific token
redis-cli GET "blacklist:<your-token>"

# Check token TTL
redis-cli TTL "blacklist:<your-token>"
```

## Troubleshooting

### Token not blacklisted after logout

- Check cache driver configuration
- Verify Redis connection if using Redis
- Check application logs for cache errors

### Token still valid after logout in multi-instance setup

- Ensure using Redis, not in-memory cache
- Verify all instances connect to same Redis server
- Check Redis connectivity from all instances

### High memory usage

- Reduce JWT_TTL to lower blacklist retention
- Monitor blacklist size growth
- Consider implementing token refresh flow
