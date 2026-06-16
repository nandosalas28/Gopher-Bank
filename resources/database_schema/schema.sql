CREATE TABLE users (
  id BIGSERIAL PRIMARY KEY,
  email VARCHAR(255) NOT NULL UNIQUE,
  first_name VARCHAR(100) NOT NULL,
  last_name VARCHAR(100) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  active BOOLEAN NOT NULL DEFAULT true,
  role VARCHAR(20) NOT NULL
);

CREATE TABLE accounts (
  id BIGSERIAL PRIMARY KEY,
  account_number VARCHAR(50) NOT NULL UNIQUE,
  user_id BIGINT NOT NULL REFERENCES users(id),
  balance BIGINT NOT NULL DEFAULT 0,
  status VARCHAR(20) NOT NULL,
  status_message VARCHAR(500),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  type VARCHAR(20) NOT NULL
);

CREATE TABLE freeze_tokens (
  id BIGSERIAL PRIMARY KEY,
  token VARCHAR(255) NOT NULL UNIQUE,
  active BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  revoked_at TIMESTAMPTZ NULL
);

CREATE TABLE freeze_records (
  id BIGSERIAL PRIMARY KEY,
  account_id BIGINT NOT NULL REFERENCES accounts(id),
  token_id BIGINT NOT NULL REFERENCES freeze_tokens(id),
  justification TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  unfreezed_at TIMESTAMPTZ NULL
);

CREATE TABLE transfers (
  id BIGSERIAL PRIMARY KEY,
  from_account_id BIGINT NOT NULL REFERENCES accounts(id),
  to_account_id BIGINT NOT NULL REFERENCES accounts(id),
  amount BIGINT NOT NULL CHECK (amount > 0),
  reference VARCHAR(500),
  status VARCHAR(20) NOT NULL,
  status_message VARCHAR(500),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  channel VARCHAR(20) NOT NULL,
  created_by_id BIGINT NOT NULL REFERENCES users(id)
);

CREATE TABLE transactions (
  id BIGSERIAL PRIMARY KEY,
  account_id BIGINT NOT NULL REFERENCES accounts(id),
  transfer_id BIGINT REFERENCES transfers(id),
  type VARCHAR(20) NOT NULL,
  amount BIGINT NOT NULL CHECK (amount > 0),
  balance_before BIGINT NOT NULL,
  balance_after BIGINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);