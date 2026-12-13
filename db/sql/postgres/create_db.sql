
----------------------------------------------------------
-- WARNING: This script should be executed by superuser --
----------------------------------------------------------



-- !!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!
-- NOT USED. DATA BASE CREATION CANNOT BE PERFORMED INSIDA A TRANSACTION
-- !!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!

CREATE DATABASE {{DB_NAME}};
CREATE USER {{DB_USER}} WITH PASSWORD '{{DB_PASSWORD}}';
GRANT ALL PRIVILEGES ON DATABASE {{DB_NAME}} TO {{DB_USER}};

-- Connect to database
--\c ekhoesdb

-- Extension is created inside the current database
--CREATE EXTENSION IF NOT EXISTS pgcrypto;
--CREATE EXTENSION IF NOT EXISTS postgis;
