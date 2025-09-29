CREATE TABLE email_verifications (
  id SERIAL PRIMARY KEY,
  client_id INT REFERENCES clients(id),
  email VARCHAR(255) NOT NULL,
  token VARCHAR(255) NOT NULL UNIQUE,
  expires_at TIMESTAMP NOT NULL,
  verified BOOLEAN DEFAULT FALSE,
  UNIQUE (client_id, email)
);
