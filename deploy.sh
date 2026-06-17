#!/bin/bash
set -a
source .env
set +a

docker compose -f prod-compose.yml --env-file .env up --build -d

echo "Waiting for server..."
until curl -sf http://localhost/api/v1/health > /dev/null 2>&1; do
  sleep 2
done
echo "Server is up."

curl -X POST http://localhost/admin/perfumes/bulk \
  -H "Authorization: Bearer $ADMIN_SECRET" \
  -H "Content-Type: application/json" \
  -d @perfumes.json