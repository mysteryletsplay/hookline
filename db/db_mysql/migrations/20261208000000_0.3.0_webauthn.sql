-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied
--
-- FIDO2/WebAuthn as a second login step.
--
-- A user can register several security keys. credential_id is the
-- base64url form of the id the authenticator chose; public_key is the COSE
-- key it signs with. sign_count is the authenticator's signature counter:
-- a login whose counter does not move forward points to a cloned key and
-- is refused.
CREATE TABLE webauthn_credentials (
    id               INTEGER PRIMARY KEY AUTO_INCREMENT,
    user_id          INTEGER NOT NULL,
    credential_id    VARCHAR(1400) CHARACTER SET ascii NOT NULL,
    public_key       BLOB NOT NULL,
    sign_count       BIGINT NOT NULL DEFAULT 0,
    aaguid           VARCHAR(36) NOT NULL DEFAULT '',
    transports       VARCHAR(255) NOT NULL DEFAULT '',
    attestation_type VARCHAR(32) NOT NULL DEFAULT '',
    backup_eligible  BOOLEAN NOT NULL DEFAULT 0,
    backup_state     BOOLEAN NOT NULL DEFAULT 0,
    user_verified    BOOLEAN NOT NULL DEFAULT 0,
    name             VARCHAR(64) NOT NULL DEFAULT '',
    created_date     DATETIME,
    last_used_date   DATETIME
);
CREATE UNIQUE INDEX idx_webauthn_credentials_credential_id ON webauthn_credentials(credential_id);
CREATE INDEX idx_webauthn_credentials_user_id ON webauthn_credentials(user_id);

-- A login in the web interface gets a session token that expires, instead
-- of the user's permanent API key. Only the SHA-256 of the token is stored.
CREATE TABLE auth_sessions (
    id           INTEGER PRIMARY KEY AUTO_INCREMENT,
    user_id      INTEGER NOT NULL,
    token_hash   VARCHAR(64) NOT NULL,
    created_date DATETIME,
    expires_date DATETIME
);
CREATE UNIQUE INDEX idx_auth_sessions_token_hash ON auth_sessions(token_hash);
CREATE INDEX idx_auth_sessions_user_id ON auth_sessions(user_id);

-- Per organization: whether every login needs a security key, and whether
-- API keys are accepted at all. Both are off for existing organizations.
ALTER TABLE organizations ADD COLUMN require_fido2 BOOLEAN NOT NULL DEFAULT 0;
ALTER TABLE organizations ADD COLUMN api_keys_disabled BOOLEAN NOT NULL DEFAULT 0;

-- +goose Down
-- SQL section 'Down' is executed when this migration is rolled back
ALTER TABLE organizations DROP COLUMN api_keys_disabled;
ALTER TABLE organizations DROP COLUMN require_fido2;
DROP TABLE auth_sessions;
DROP TABLE webauthn_credentials;
