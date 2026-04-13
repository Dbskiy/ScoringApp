CREATE TABLE IF NOT EXISTS application_decisions (
                                                     id UUID PRIMARY KEY,
                                                     application_id UUID NOT NULL REFERENCES credit_applications(id) ON DELETE CASCADE,
    operator_id UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    decision TEXT NOT NULL CHECK (
                                     decision IN ('approved', 'rejected')
    ),
    comment TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE INDEX IF NOT EXISTS idx_application_decisions_application_id
    ON application_decisions(application_id);

CREATE INDEX IF NOT EXISTS idx_application_decisions_operator_id
    ON application_decisions(operator_id);

CREATE INDEX IF NOT EXISTS idx_application_decisions_created_at
    ON application_decisions(created_at);