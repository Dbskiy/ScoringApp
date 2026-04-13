CREATE TABLE IF NOT EXISTS credit_history_snapshots (
                                                        id UUID PRIMARY KEY,
                                                        application_id UUID NOT NULL REFERENCES credit_applications(id) ON DELETE CASCADE,

    bureau_loans_count DOUBLE PRECISION NOT NULL DEFAULT 0 CHECK (bureau_loans_count >= 0),
    bureau_active_loans DOUBLE PRECISION NOT NULL DEFAULT 0 CHECK (bureau_active_loans >= 0),
    bureau_total_credit_sum DOUBLE PRECISION NOT NULL DEFAULT 0 CHECK (bureau_total_credit_sum >= 0),
    bureau_total_debt DOUBLE PRECISION NOT NULL DEFAULT 0 CHECK (bureau_total_debt >= 0),
    bureau_total_overdue DOUBLE PRECISION NOT NULL DEFAULT 0 CHECK (bureau_total_overdue >= 0),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE INDEX IF NOT EXISTS idx_credit_history_snapshots_application_id
    ON credit_history_snapshots(application_id);

CREATE INDEX IF NOT EXISTS idx_credit_history_snapshots_created_at
    ON credit_history_snapshots(created_at);