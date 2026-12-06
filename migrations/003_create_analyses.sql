CREATE TABLE analyses (
    id BIGSERIAL PRIMARY KEY,
    patient_id BIGINT NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    hgb NUMERIC(10,2) NOT NULL,
    rbc NUMERIC(10,2) NOT NULL,
    hct NUMERIC(10,2) NOT NULL,
    mcv NUMERIC(10,2) NOT NULL,
    plt NUMERIC(10,2) NOT NULL,
    wbc NUMERIC(10,2) NOT NULL,
    neut NUMERIC(10,2) NOT NULL,
    lymph NUMERIC(10,2) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'PROCESSING', 'COMPLETED', 'FAILED')),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    processed_at TIMESTAMP
);

CREATE INDEX idx_analyses_patient_id ON analyses(patient_id);
CREATE INDEX idx_analyses_status ON analyses(status);
