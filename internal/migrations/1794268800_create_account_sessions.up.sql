CREATE TABLE account_sessions (
    token_digest BLOB PRIMARY KEY NOT NULL,
    account_id INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    expires_at INTEGER NOT NULL
);

CREATE INDEX account_sessions_expiry ON account_sessions (expires_at);

CREATE TRIGGER revoke_sessions_on_password_change
AFTER UPDATE OF password_hash ON accounts
BEGIN
    DELETE FROM account_sessions WHERE account_id = OLD.id;
END;

CREATE TRIGGER prune_expired_sessions
AFTER INSERT ON account_sessions
BEGIN
    DELETE FROM account_sessions WHERE expires_at <= unixepoch();
END;
