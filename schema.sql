CREATE TABLE user (
    user_id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(32) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT current_timestamp
);

INSERT INTO
    user (name)
VALUES
    ('Lorenzo'),
    ('Francesca'),
    ('Chiara');

CREATE TABLE movement (
    movement_id INTEGER PRIMARY KEY AUTOINCREMENT,
    amount NUMERIC(12, 2) NOT NULL,
    type VARCHAR(32) NOT NULL CHECK (type IN ('expense', 'settlement')),
    expense_id INTEGER REFERENCES expense,
    created_at DATETIME NOT NULL DEFAULT current_timestamp
);

DROP TABLE expense;

CREATE TABLE expense (
    expense_id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(255) NOT NULL,
    amount NUMERIC(12, 2) NOT NULL,
    payer_id INTEGER REFERENCES user,
    created_at DATETIME NOT NULL DEFAULT current_timestamp
);

INSERT INTO expense
    (name, amount, payer_id)
VALUES
    ('Highway', 35, 1),
    ('Gas', 80, 1);
