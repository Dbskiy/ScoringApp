CREATE TABLE IF NOT EXISTS scoring_results (
                                               id UUID PRIMARY KEY,
                                               application_id UUID NOT NULL REFERENCES credit_applications(id) ON DELETE CASCADE,
    default_probability DOUBLE PRECISION NOT NULL CHECK (default_probability >= 0 AND default_probability <= 1),
    score INT NOT NULL CHECK (score >= 0 AND score <= 900),
    risk_category TEXT NOT NULL CHECK (
                                          risk_category IN ('LOW', 'MEDIUM', 'HIGH')
    ),
    preliminary_decision TEXT NOT NULL CHECK (
                                                 preliminary_decision IN ('APPROVED', 'MANUAL_REVIEW', 'REJECTED')
    ),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE INDEX IF NOT EXISTS idx_scoring_results_application_id
    ON scoring_results(application_id);

CREATE INDEX IF NOT EXISTS idx_scoring_results_created_at
    ON scoring_results(created_at);