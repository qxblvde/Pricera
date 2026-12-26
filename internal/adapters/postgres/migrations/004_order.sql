CREATE INDEX outbox_product_revision ON outbox_messages
 ((payload->>'productId'), (COALESCE((payload->>'revision')::bigint,0)))
 WHERE processed_at IS NULL AND dead_lettered_at IS NULL;
