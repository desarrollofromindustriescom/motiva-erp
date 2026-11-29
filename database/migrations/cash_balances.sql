/* sql-formatter-disable */
-- Initial amount of the general cash balance (cents): the sum of the capital of the migrated loans
-- (37500), registered with its deposit (the day before the first loan). movements.sql then withdraws the loans
-- & deposits the payments, & leaves the balance with what is left
UPDATE cash_balances
SET
   amount = 3750000,
   last_update = CURRENT_TIMESTAMP
WHERE
   user_id IS NULL;

INSERT INTO
   movements (folio, amount, type, created_at, cash_balance_id, user_id)
SELECT
   'MV-' || LPAD(nextval('movements_folio_seq')::text, 29, '0'),
   3750000,
   'deposit'::movement_type,
   '2026-09-18 00:00:00'::timestamp,
   cash_balances.id,
   users.id
FROM
   cash_balances,
   users
WHERE
   cash_balances.user_id IS NULL
   AND users.username = 'root';
