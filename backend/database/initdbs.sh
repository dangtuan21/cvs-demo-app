#!/bin/bash

# Drop and recreate cvs_demo in Docker

docker exec cvs_demo_postgres psql -U postgres -c "DROP DATABASE IF EXISTS cvs_demo;"
docker exec cvs_demo_postgres psql -U postgres -c "CREATE DATABASE cvs_demo;"
docker exec cvs_demo_postgres psql -U postgres -d cvs_demo -f /docker-entrypoint-initdb.d/schema.sql

# Drop and recreate cvs_demo_test in Docker

docker exec cvs_demo_postgres_test psql -U postgres -c "DROP DATABASE IF EXISTS cvs_demo_test;"
docker exec cvs_demo_postgres_test psql -U postgres -c "CREATE DATABASE cvs_demo_test;"
docker exec cvs_demo_postgres_test psql -U postgres -d cvs_demo_test -f /docker-entrypoint-initdb.d/schema.sql

echo "Both cvs_demo and cvs_demo_test databases have been recreated and seeded in Docker."
