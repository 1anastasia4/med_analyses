CREATE TABLE results (
    id BIGSERIAL PRIMARY KEY,
    analysis_id BIGINT NOT NULL UNIQUE REFERENCES analyses(id) ON DELETE CASCADE,
    overall_status VARCHAR(20) NOT NULL CHECK (overall_status IN ('NORMAL', 'PATHOLOGY')),
    summary TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_results_analysis_id ON results(analysis_id);
