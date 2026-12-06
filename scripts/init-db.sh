#!/bin/bash
set -e

echo "Running LabControl database initialization..."

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    -- Migrations will be applied by make migrate if needed
    -- This script ensures the database is ready
    SELECT 'Database ready' AS status;
EOSQL

echo "Initialization complete. Run 'make migrate && make seed' after startup if tables are missing."
