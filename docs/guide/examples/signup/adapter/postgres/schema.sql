CREATE TABLE IF NOT EXISTS users (
    id              text COLLATE "C" CONSTRAINT users_pkey PRIMARY KEY,
    name            text COLLATE "C" NOT NULL,
    email           text NOT NULL CONSTRAINT users_email_key UNIQUE,
    token_hash      text CONSTRAINT users_token_hash_key UNIQUE, -- hex, NULL when there is no token
    token_issued_at timestamptz,                                 -- NULL when there is no token
    confirmed_at    timestamptz,                                 -- NULL until confirmed
    version         bigint NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS outbox (
    id         bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT outbox_pkey PRIMARY KEY,
    type       text NOT NULL,
    payload    jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS notifications (
    event_id    bigint CONSTRAINT notifications_pkey PRIMARY KEY,
    result      text NOT NULL CONSTRAINT notifications_result_check CHECK (result IN ('sent', 'rejected')),
    recorded_at timestamptz NOT NULL
);
