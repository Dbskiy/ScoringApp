CREATE TABLE IF NOT EXISTS credit_applications (
                                                   id UUID PRIMARY KEY,
                                                   client_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    application_number TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL CHECK (
                                   status IN ('under_review', 'manual_review', 'approved', 'rejected')
    ),

    credit_amount DOUBLE PRECISION NOT NULL CHECK (credit_amount > 0),
    credit_term_years INT NOT NULL CHECK (credit_term_years > 0),
    purpose TEXT NOT NULL,
    full_name TEXT NOT NULL,
    phone TEXT NOT NULL,
    consent BOOLEAN NOT NULL DEFAULT FALSE,

    passport TEXT NOT NULL,
    birth_date TEXT NOT NULL,
    birth_place TEXT NOT NULL,
    department_code TEXT NOT NULL,
    issue_date TEXT NOT NULL,
    issued_by TEXT NOT NULL,
    postal_code TEXT NOT NULL,
    region TEXT NOT NULL,
    street TEXT NOT NULL,
    house TEXT NOT NULL,
    building TEXT NOT NULL DEFAULT '',
    apartment TEXT NOT NULL DEFAULT '',

    employment_type TEXT NOT NULL CHECK (
                                            employment_type IN ('official', 'self-employed', 'unofficial', 'unemployed')
    ),
    organization TEXT NOT NULL DEFAULT '',
    position TEXT NOT NULL DEFAULT '',
    experience_years INT NOT NULL DEFAULT 0 CHECK (experience_years >= 0),
    experience_months INT NOT NULL DEFAULT 0 CHECK (experience_months >= 0),
    experience_days INT NOT NULL DEFAULT 0 CHECK (experience_days >= 0),
    work_address TEXT NOT NULL DEFAULT '',

    monthly_income DOUBLE PRECISION NOT NULL CHECK (monthly_income >= 0),
    family_status TEXT NOT NULL CHECK (
                                          family_status IN ('married', 'single')
    ),
    snils TEXT NOT NULL,
    education TEXT NOT NULL CHECK (
                                      education IN ('basic', 'secondary', 'professional', 'higher')
    ),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

CREATE INDEX IF NOT EXISTS idx_credit_applications_client_id
    ON credit_applications(client_id);

CREATE INDEX IF NOT EXISTS idx_credit_applications_status
    ON credit_applications(status);

CREATE INDEX IF NOT EXISTS idx_credit_applications_created_at
    ON credit_applications(created_at);

CREATE INDEX IF NOT EXISTS idx_credit_applications_application_number
    ON credit_applications(application_number);