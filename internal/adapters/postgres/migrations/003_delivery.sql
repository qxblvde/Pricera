ALTER TABLE products ADD COLUMN revision bigint NOT NULL DEFAULT 0;
ALTER TABLE price_history ADD COLUMN revision bigint;
CREATE UNIQUE INDEX history_revision ON price_history(product_id,revision DESC);
ALTER TABLE outbox_messages ADD COLUMN claim_id uuid;
CREATE TABLE price_projection (
 product_id uuid PRIMARY KEY, price numeric(18,2) NOT NULL, revision bigint NOT NULL
);
-- Existing v1 events lack a sequence. Bootstrap the projection before accepting newer revisions.
INSERT INTO price_projection SELECT id,current_price,0 FROM products;
