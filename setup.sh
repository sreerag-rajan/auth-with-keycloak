#!/bin/bash

# Keycloak Setup Script
# This script helps you set up Keycloak for the auth service

echo "=== Keycloak Setup Helper ==="
echo ""
echo "Please follow these steps:"
echo ""
echo "1. Open http://localhost:9080 in your browser"
echo "2. Login with admin/admin"
echo "3. Create a new realm called 'my-app-realm'"
echo "4. Create a client with:"
echo "   - Client ID: auth-service"
echo "   - Client authentication: ON"
echo "   - Direct access grants: ON"
echo "   - Service accounts: ON"
echo "5. Copy the client secret from the Credentials tab"
echo ""
read -p "Have you completed the setup? (y/n) " -n 1 -r
echo ""

if [[ $REPLY =~ ^[Yy]$ ]]
then
    echo ""
    read -p "Enter the client secret: " CLIENT_SECRET
    echo ""
    echo "Creating .env file..."
    
    cat > .env << EOF
KEYCLOAK_URL=http://localhost:9080
KEYCLOAK_REALM=my-app-realm
KEYCLOAK_CLIENT_ID=auth-service
KEYCLOAK_CLIENT_SECRET=$CLIENT_SECRET
PORT=9081
EOF
    
    echo ".env file created!"
    echo ""
    echo "You can now run the service with:"
    echo "  source .env"
    echo "  go run main.go"
    echo ""
    echo "Or test the API:"
    echo "  curl -X POST http://localhost:9081/api/v1/auth/register \\"
    echo "    -H 'Content-Type: application/json' \\"
    echo "    -d '{\"username\": \"testuser\", \"email\": \"test@example.com\", \"password\": \"password123\"}'"
fi
