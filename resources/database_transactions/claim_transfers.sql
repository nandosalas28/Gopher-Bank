BEGIN;

WITH claimed_transfers AS (
  SELECT id
  FROM transfers
  WHERE status = 'PENDING'
  ORDER BY created_at ASC
  LIMIT 10 FOR
  UPDATE SKIP LOCKED
)
UPDATE transfers
SET status = 'PROCESSING'
WHERE id IN (
    SELECT id
    FROM claimed_transfers
  )
RETURNING *;

COMMIT;