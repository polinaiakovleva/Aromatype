ALTER TABLE users
    ADD COLUMN IF NOT EXISTS aroma_type               VARCHAR(20)  NULL,
    ADD COLUMN IF NOT EXISTS aroma_type_explanation   TEXT         NULL,
    ADD COLUMN IF NOT EXISTS aroma_type_families      JSONB        NULL,
    ADD COLUMN IF NOT EXISTS aroma_survey_completed_at TIMESTAMP   NULL;
