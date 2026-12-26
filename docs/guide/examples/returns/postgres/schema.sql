CREATE TABLE orders (
    id           text PRIMARY KEY,
    email        text NOT NULL,
    delivered_at timestamptz, -- NULL until delivered
    returned_at  timestamptz  -- NULL until returned
);
