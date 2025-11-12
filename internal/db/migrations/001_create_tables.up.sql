CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username TEXT NOT NULL,
    points INTEGER DEFAULT 0,
    referrer INTEGER REFERENCES users(id)
);

CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    reward INTEGER NOT NULL
);

INSERT INTO tasks(name, reward) VALUES ('telegram', 10), ('twitter', 5);
