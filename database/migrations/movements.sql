/* sql-formatter-disable */
-- Movements of the general cash balance of the migrated loans, in the order they happened: the
-- withdrawal of every loan (the day it was granted) & the deposit of every payment received. The
-- folios follow that order. The balance is left with the result of all its movements.
INSERT INTO
   movements (
      folio,
      amount,
      type,
      created_at,
      cash_balance_id,
      recipient_loan_id,
      origin_payment_id,
      user_id
   )
SELECT
   'MV-' || LPAD(nextval('movements_folio_seq')::text, 29, '0'),
   ordered.amount,
   ordered.type::movement_type,
   ordered.at,
   ordered.balance_id,
   ordered.loan_id,
   ordered.payment_id,
   ordered.user_id
FROM
   (
      SELECT
         migrated.type,
         migrated.amount,
         migrated.at,
         general.id AS balance_id,
         CASE WHEN migrated.type = 'withdrawal' THEN loans.id END AS loan_id,
         payments.id AS payment_id,
         admin.id AS user_id
      FROM
         (
            VALUES
               ('withdrawal', 'LN-000000000000000000000035909-2', NULL::timestamp, 500000, '2026-09-19 00:00:00'::timestamp),
               ('withdrawal', 'LN-00000000000000000000000359012', NULL::timestamp, 700000, '2026-09-24 00:00:00'::timestamp),
               ('deposit', 'LN-000000000000000000000035909-2', '2026-09-26 00:00:00'::timestamp, 60000, '2026-09-26 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000359012', '2026-10-01 00:00:00'::timestamp, 84000, '2026-10-01 00:00:00'::timestamp),
               ('deposit', 'LN-000000000000000000000035909-2', '2026-10-03 00:00:00'::timestamp, 60000, '2026-10-03 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000359012', '2026-10-08 00:00:00'::timestamp, 84000, '2026-10-08 00:00:00'::timestamp),
               ('deposit', 'LN-000000000000000000000035909-2', '2026-10-10 00:00:00'::timestamp, 60000, '2026-10-10 00:00:00'::timestamp),
               ('withdrawal', 'LN-00000000000000000000000035901', NULL::timestamp, 400000, '2026-10-12 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000359012', '2026-10-15 00:00:00'::timestamp, 84000, '2026-10-15 00:00:00'::timestamp),
               ('deposit', 'LN-000000000000000000000035909-2', '2026-10-17 00:00:00'::timestamp, 60000, '2026-10-17 00:00:00'::timestamp),
               ('withdrawal', 'LN-00000000000000000000000035902', NULL::timestamp, 300000, '2026-10-19 00:00:00'::timestamp),
               ('withdrawal', 'LN-00000000000000000000000035903', NULL::timestamp, 200000, '2026-10-19 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035901', '2026-10-19 00:00:00'::timestamp, 48000, '2026-10-19 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000359012', '2026-10-22 00:00:00'::timestamp, 84000, '2026-10-22 00:00:00'::timestamp),
               ('deposit', 'LN-000000000000000000000035909-2', '2026-10-24 00:00:00'::timestamp, 60000, '2026-10-24 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035901', '2026-10-26 00:00:00'::timestamp, 48000, '2026-10-26 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035902', '2026-10-26 00:00:00'::timestamp, 36000, '2026-10-26 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035903', '2026-10-26 00:00:00'::timestamp, 24000, '2026-10-26 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000359012', '2026-10-29 00:00:00'::timestamp, 84000, '2026-10-29 00:00:00'::timestamp),
               ('deposit', 'LN-000000000000000000000035909-2', '2026-10-31 00:00:00'::timestamp, 60000, '2026-10-31 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035901', '2026-11-02 00:00:00'::timestamp, 48000, '2026-11-02 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035902', '2026-11-02 00:00:00'::timestamp, 36000, '2026-11-02 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035903', '2026-11-02 00:00:00'::timestamp, 24000, '2026-11-02 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000359012', '2026-11-05 00:00:00'::timestamp, 84000, '2026-11-05 00:00:00'::timestamp),
               ('deposit', 'LN-000000000000000000000035909-2', '2026-11-07 00:00:00'::timestamp, 60000, '2026-11-07 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035901', '2026-11-09 00:00:00'::timestamp, 48000, '2026-11-09 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035902', '2026-11-09 00:00:00'::timestamp, 36000, '2026-11-09 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035903', '2026-11-09 00:00:00'::timestamp, 24000, '2026-11-09 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000359012', '2026-11-12 00:00:00'::timestamp, 84000, '2026-11-12 00:00:00'::timestamp),
               ('deposit', 'LN-000000000000000000000035909-2', '2026-11-14 00:00:00'::timestamp, 60000, '2026-11-14 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035901', '2026-11-16 00:00:00'::timestamp, 48000, '2026-11-16 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035902', '2026-11-16 00:00:00'::timestamp, 36000, '2026-11-16 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035903', '2026-11-16 00:00:00'::timestamp, 24000, '2026-11-16 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000359012', '2026-11-19 00:00:00'::timestamp, 84000, '2026-11-19 00:00:00'::timestamp),
               ('withdrawal', 'LN-00000000000000000000000035910', NULL::timestamp, 400000, '2026-11-20 00:00:00'::timestamp),
               ('deposit', 'LN-000000000000000000000035909-2', '2026-11-21 00:00:00'::timestamp, 60000, '2026-11-21 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035901', '2026-11-23 00:00:00'::timestamp, 48000, '2026-11-23 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035902', '2026-11-23 00:00:00'::timestamp, 36000, '2026-11-23 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035903', '2026-11-23 00:00:00'::timestamp, 24000, '2026-11-23 00:00:00'::timestamp),
               ('withdrawal', 'LN-00000000000000000000000035911', NULL::timestamp, 1000000, '2026-11-24 00:00:00'::timestamp),
               ('withdrawal', 'LN-00000000000000000000000035912', NULL::timestamp, 250000, '2026-11-26 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000359012', '2026-11-26 00:00:00'::timestamp, 84000, '2026-11-26 00:00:00'::timestamp),
               ('deposit', 'LN-00000000000000000000000035910', '2026-11-27 00:00:00'::timestamp, 48000, '2026-11-27 00:00:00'::timestamp),
               ('deposit', 'LN-000000000000000000000035909-2', '2026-11-28 00:00:00'::timestamp, 60000, '2026-11-28 00:00:00'::timestamp)
         ) AS migrated (type, folio, expected, amount, at)
         INNER JOIN loans ON loans.folio = migrated.folio
         LEFT JOIN payments ON payments.loan_id = loans.id AND payments.expected_payment_date = migrated.expected
         CROSS JOIN cash_balances AS general
         CROSS JOIN users AS admin
      WHERE
         general.user_id IS NULL
         AND admin.username = 'root'
      ORDER BY
         migrated.at,
         migrated.type = 'deposit',
         migrated.expected
   ) AS ordered;

UPDATE cash_balances
SET
   amount = (
      SELECT
         COALESCE(SUM(CASE WHEN movements.type = 'deposit' THEN movements.amount ELSE -movements.amount END), 0)
      FROM
         movements
      WHERE
         movements.cash_balance_id = cash_balances.id
   ),
   last_update = CURRENT_TIMESTAMP
WHERE
   user_id IS NULL;
