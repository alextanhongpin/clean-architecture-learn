CREATE TABLE wallets (
    id      text PRIMARY KEY,
    balance bigint NOT NULL CONSTRAINT wallets_balance_check CHECK (balance >= 0)
);
