#!/bin/bash
echo "Are you sure you want to clean the developer database? This will drop the 'shop-cms' database and re-insert predefined roles. (y/N)"
read -r response
if [[ "$response" != "y" && "$response" != "Y" ]]; then
    echo "Operation cancelled."
    exit 1
fi

echo "Cleaning and resetting MongoDB database..."
docker compose -f docker-compose.dev.yml exec mongo mongosh shop-cms --eval "db.dropDatabase()"
echo "Inserting predefined roles..."
docker compose -f docker-compose.dev.yml exec go-app go run main.go --init-roles
