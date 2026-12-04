-- Write your migrate up statements here

CREATE INDEX IF NOT EXISTS idx_products_created_id ON products (created_at DESC, id DESC);

---- create above / drop below ----

DROP INDEX IF EXISTS idx_products_created_id;

-- Write your migrate down statements here. If this migration is irreversible
-- Then delete the separator line above.
