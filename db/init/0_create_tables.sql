-- Create a new table 'users' with a primary key and columns
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    email_address TEXT NOT NULL
);

CREATE TABLE admins (
    id INTEGER UNIQUE REFERENCES users (id)
);

CREATE TYPE STATUS AS ENUM ('new', 'open', 'paused', 'resolved', 'closed', 'cancelled');

-- Create a new table 'tickets' with a primary key and columns
CREATE TABLE tickets (
    id SERIAL PRIMARY KEY,
    is_incident BOOLEAN NOT NULL,
    priority SMALLINT NOT NULL DEFAULT 4,
    status STATUS NOT NULL DEFAULT 'new',
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    location TEXT NOT NULL,
    telephone_number TEXT,
    created_by INTEGER REFERENCES users (id) NOT NULL,
    on_behalf_of INTEGER REFERENCES users (id),
    assigned_to INTEGER REFERENCES admins (id),

    CHECK (priority > 0 AND priority < 5)
);
