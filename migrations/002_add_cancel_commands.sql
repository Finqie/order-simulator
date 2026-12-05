ALTER TABLE order_commands
ADD COLUMN kind TEXT NOT NULL DEFAULT 'place' CHECK (kind IN ('place', 'cancel')),
ADD COLUMN target_id BIGINT DEFAULT NULL REFERENCES order_commands(ID),
ALTER COLUMN side DROP NOT NULL,
ALTER COLUMN owner DROP NOT NULL,
ALTER COLUMN amount DROP NOT NULL,
ALTER COLUMN limit_price DROP NOT NULL,
ADD CONSTRAINT fields_match_kind CHECK
    ((kind = 'place' AND side IS NOT NULL AND owner IS NOT NULL AND amount IS NOT NULL AND limit_price IS NOT NULL AND target_id IS NULL)
    OR
    (kind = 'cancel' AND target_id IS NOT NULL AND side IS NULL AND owner IS NULL AND amount IS NULL AND limit_price IS NULL))
;

