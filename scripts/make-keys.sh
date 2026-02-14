#!/bin/bash

# Create keys directory
mkdir -p keys

# Generate private key
openssl genrsa -out keys/private.pem 4096

# Generate public key
openssl rsa -in keys/private.pem -pubout -out keys/public.pem

echo "Keys generated successfully in keys/ directory"
