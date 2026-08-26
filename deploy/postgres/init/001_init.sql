CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    api_key TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Seed a project for local development so /collect works out of the box.
INSERT INTO projects (name, api_key)
VALUES ('Local Dev Project', 'dev_local_test_key')
ON CONFLICT (api_key) DO NOTHING;
