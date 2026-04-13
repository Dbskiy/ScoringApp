CREATE TABLE IF NOT EXISTS manual_verifications (
                                                    id UUID PRIMARY KEY,
                                                    application_id UUID NOT NULL REFERENCES credit_applications(id) ON DELETE CASCADE,
    operator_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    result TEXT NOT NULL,
    comment TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE INDEX IF NOT EXISTS idx_manual_verifications_application_id
    ON manual_verifications(application_id);