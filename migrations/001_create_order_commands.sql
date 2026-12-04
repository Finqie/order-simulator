CREATE TABLE order_commands(
    ID BIGINT PRIMARY KEY,
    side INT NOT NULL CHECK (side IN (1, 2)),
    owner TEXT NOT NULL,
    amount INTEGER NOT NULL CHECK (amount > 0),
    limit_price INTEGER NOT NULL CHECK (limit_price > 0)
);