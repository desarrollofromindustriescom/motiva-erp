/* sql-formatter-disable */
-- All the money of the migrated loans came from the general cash balance (no investor,
-- no percentage): the movement of the money is the initial amount of the cash balance
INSERT INTO
   loan_details (amount, cash_balance_id, loan_id)
SELECT
   migrated.amount,
   general.id,
   loans.id
FROM
   (
      VALUES
         ('LN-000000000000000000000035909-2', 500000),
         ('LN-00000000000000000000000359012', 700000),
         ('LN-00000000000000000000000035901', 400000),
         ('LN-00000000000000000000000035902', 300000),
         ('LN-00000000000000000000000035903', 200000),
         ('LN-00000000000000000000000035910', 400000),
         ('LN-00000000000000000000000035911', 1000000),
         ('LN-00000000000000000000000035912', 250000)
   ) AS migrated (folio, amount)
   INNER JOIN loans ON loans.folio = migrated.folio
   CROSS JOIN cash_balances AS general
WHERE
   general.user_id IS NULL;
