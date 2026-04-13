CREATE TABLE IF NOT EXISTS audit_logs (
                                          id UUID PRIMARY KEY,
                                          user_id UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    role TEXT NULL CHECK (
                             role IN ('client', 'operator', 'admin')
    ),
    action TEXT NOT NULL,
    entity_type TEXT NOT NULL CHECK (
                                        entity_type IN ('user', 'application', 'otp', 'scoring', 'verification', 'decision', 'report', 'auth')
    ),
    entity_id UUID NULL,
    result TEXT NOT NULL CHECK (
                                   result IN ('success', 'failure')
    ),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id
    ON audit_logs(user_id);

CREATE INDEX IF NOT EXISTS idx_audit_logs_entity_type
    ON audit_logs(entity_type);

CREATE INDEX IF NOT EXISTS idx_audit_logs_entity_id
    ON audit_logs(entity_id);

CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at
    ON audit_logs(created_at);