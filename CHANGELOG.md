# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Initial Fiber application skeleton with domain groups for /cms, /warehouse, and /auth.
- Database layer with GORM, SQLite driver support, and migrations for CMS and warehouse models.
- CMS services, repositories, and handlers for categories and products.
- Warehouse services, repositories, and handlers for inventory and cycle count sessions.
- Complete JWT-based authentication system with:
  - User registration with bcrypt password hashing
  - Login endpoint with JWT token generation
  - User model and repository with database persistence
  - Protected endpoint middleware with JWT validation
  - Token blacklist system for secure logout
- Cache abstraction layer (`internal/cache/`) supporting:
  - In-memory cache implementation for development
  - Redis cache implementation for production
  - Factory pattern for easy driver switching via configuration
  - Interface-based design for future extensibility (database cache, etc.)
- Logout functionality with token revocation and blacklisting
- Authentication middleware for protecting CMS and warehouse endpoints
- Configuration support for cache driver selection (CACHE_DRIVER env var)
- Redis client integration with go-redis/v9
- Comprehensive authentication documentation (docs/AUTHENTICATION.md)
- Environment configuration example (.env.example)
- Test script for authentication flow (scripts/test_auth.sh)

### Changed

- Updated auth service to use database-backed users instead of hardcoded credentials
- Protected all /cms and /warehouse endpoints with authentication middleware
- Enhanced configuration with cache and Redis settings

### Security

- Implemented bcrypt password hashing with cost factor 12
- Added token blacklisting to prevent token reuse after logout
- JWT tokens now include user ID and username in claims
- Tokens automatically expire and are removed from blacklist after TTL

### Changed

### Deprecated

### Removed

### Fixed

### Security
