CREATE TABLE indicator_reference_values (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(10) NOT NULL,
    name VARCHAR(100) NOT NULL,
    unit VARCHAR(20) NOT NULL,
    gender VARCHAR(10) NOT NULL CHECK (gender IN ('MALE', 'FEMALE')),
    min_value NUMERIC(10,2) NOT NULL,
    max_value NUMERIC(10,2) NOT NULL,
    UNIQUE (code, gender)
);

CREATE INDEX idx_ref_code_gender ON indicator_reference_values(code, gender);
