#!/bin/bash

# Authentication Test Script
# This script demonstrates the authentication flow

API_BASE="http://localhost:8883"

echo "=== Testing Agrodata API Authentication ==="
echo ""

# 1. Test health endpoint
echo "1. Testing health endpoint..."
curl -s "$API_BASE/health" | jq .
echo -e "\n"

# 2. Register a new user
echo "2. Registering new user..."
REGISTER_RESPONSE=$(curl -s -X POST "$API_BASE/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }')
echo "$REGISTER_RESPONSE" | jq .
echo -e "\n"

# 3. Login with the user
echo "3. Logging in..."
LOGIN_RESPONSE=$(curl -s -X POST "$API_BASE/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }')
echo "$LOGIN_RESPONSE" | jq .
TOKEN=$(echo "$LOGIN_RESPONSE" | jq -r '.data.token')
echo -e "\n"

# 4. Test protected endpoint without token
echo "4. Accessing protected endpoint without token (should fail)..."
curl -s "$API_BASE/cms/categories" | jq .
echo -e "\n"

# 5. Test protected endpoint with token
echo "5. Accessing protected endpoint with token (should succeed)..."
curl -s "$API_BASE/cms/categories" \
  -H "Authorization: Bearer $TOKEN" | jq .
echo -e "\n"

# 6. Get current user info
echo "6. Getting current user info..."
curl -s "$API_BASE/auth/me" \
  -H "Authorization: Bearer $TOKEN" | jq .
echo -e "\n"

# 7. Logout user
echo "7. Logging out user..."
curl -s -X POST "$API_BASE/auth/logout" \
  -H "Authorization: Bearer $TOKEN" | jq .
echo -e "\n"

# 8. Try to access protected endpoint after logout (should fail)
echo "8. Trying to access protected endpoint after logout (should fail)..."
curl -s "$API_BASE/cms/categories" \
  -H "Authorization: Bearer $TOKEN" | jq .
echo -e "\n"

# 9. Test with invalid token
echo "9. Testing with invalid token (should fail)..."
curl -s "$API_BASE/cms/categories" \
  -H "Authorization: Bearer invalid_token" | jq .
echo -e "\n"

echo "=== Test Complete ==="
