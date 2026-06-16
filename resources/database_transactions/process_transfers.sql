BEGIN;

SELECT *
FROM transfers
WHERE id = :transfer_id FOR
UPDATE;

SELECT *
FROM accounts
WHERE id = :from_account_id FOR
UPDATE;

SELECT *
FROM accounts
WHERE id = :to_account_id FOR
UPDATE;

SAVEPOINT sp;

UPDATE accounts
SET balance = balance - :amount
WHERE id = :from_account_id;

UPDATE accounts
SET balance = balance + :amount
WHERE id = :to_account_id;

INSERT INTO transactions (
    account_id,
    transfer_id,
    type,
    amount,
    balance_before,
    balance_after
  )
VALUES (
    :from_account_id,
    :transfer_id,
    'TRANSFER_OUT',
    :amount,
    :old_from_balance,
    :old_from_balance - :amount
  );

INSERT INTO transactions (
    account_id,
    transfer_id,
    type,
    amount,
    balance_before,
    balance_after
  )
VALUES (
    :to_account_id,
    :transfer_id,
    'TRANSFER_IN',
    :amount,
    :old_to_balance,
    :old_to_balance + :amount
  );

UPDATE transfers
SET status = 'COMPLETED'
WHERE id = :transfer_id;

COMMIT;