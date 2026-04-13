CREATE TABLE IF NOT EXISTS external_verification_results (
                                                             id UUID PRIMARY KEY,
                                                             application_id UUID NOT NULL REFERENCES credit_applications(id) ON DELETE CASCADE,

    passport_valid BOOLEAN NOT NULL DEFAULT FALSE,
    passport_status_code INTEGER NOT NULL DEFAULT 0,
    passport_status_text TEXT NOT NULL DEFAULT '',

    employer_verified BOOLEAN NOT NULL DEFAULT FALSE,
    employer_active BOOLEAN NOT NULL DEFAULT FALSE,
    employer_status_text TEXT NOT NULL DEFAULT '',

    fssp_debt_found BOOLEAN NOT NULL DEFAULT FALSE,
    fssp_debt_count INTEGER NOT NULL DEFAULT 0,
    fssp_total_debt DOUBLE PRECISION NOT NULL DEFAULT 0,

    bankruptcy_found BOOLEAN NOT NULL DEFAULT FALSE,
    bankruptcy_status TEXT NOT NULL DEFAULT '',
    bankruptcy_case_number TEXT NOT NULL DEFAULT '',
    bankruptcy_active BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE INDEX IF NOT EXISTS idx_external_verification_results_application_id
    ON external_verification_results(application_id);

CREATE INDEX IF NOT EXISTS idx_external_verification_results_created_at
    ON external_verification_results(created_at);