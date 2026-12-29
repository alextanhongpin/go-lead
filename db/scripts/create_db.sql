-- NOTE: CREATE DATABASE cannot run inside a transaction block.
-- For a value/literal (e.g., in a WHERE clause): Use :'VARIABLE_NAME'. This quotes the value as a string literal.
-- For an identifier (e.g., a table or column name): Use :"VARIABLE_NAME". This quotes the value as an SQL identifier.
CREATE USER :"user" WITH ENCRYPTED PASSWORD :'password';
CREATE DATABASE :"name" OWNER :"user";
GRANT ALL PRIVILEGES ON DATABASE :"name" TO :"user";
