/* sql-formatter-disable */
-- Money already received, approved: every loan is up to date, so each payment due until 2026-11-29
-- was paid in full on its day. The real date & way of payment aren't known, they are registered as cash
INSERT INTO
   payment_details (amount, type, payment_date, payment_id, payment_type, status_id)
SELECT
   migrated.amount,
   migrated.type::loan_payment_type,
   migrated.paid_at,
   payments.id,
   'cash'::loan_payment_method,
   '052c0113-4293-4619-880a-f158aecdd476'::uuid
FROM
   (
      VALUES
         ('LN-000000000000000000000035909-2', '2026-09-26 00:00:00'::timestamp, 60000, 'regular', '2026-09-26 00:00:00'::timestamp),
         ('LN-000000000000000000000035909-2', '2026-10-03 00:00:00'::timestamp, 60000, 'regular', '2026-10-03 00:00:00'::timestamp),
         ('LN-000000000000000000000035909-2', '2026-10-10 00:00:00'::timestamp, 60000, 'regular', '2026-10-10 00:00:00'::timestamp),
         ('LN-000000000000000000000035909-2', '2026-10-17 00:00:00'::timestamp, 60000, 'regular', '2026-10-17 00:00:00'::timestamp),
         ('LN-000000000000000000000035909-2', '2026-10-24 00:00:00'::timestamp, 60000, 'regular', '2026-10-24 00:00:00'::timestamp),
         ('LN-000000000000000000000035909-2', '2026-10-31 00:00:00'::timestamp, 60000, 'regular', '2026-10-31 00:00:00'::timestamp),
         ('LN-000000000000000000000035909-2', '2026-11-07 00:00:00'::timestamp, 60000, 'regular', '2026-11-07 00:00:00'::timestamp),
         ('LN-000000000000000000000035909-2', '2026-11-14 00:00:00'::timestamp, 60000, 'regular', '2026-11-14 00:00:00'::timestamp),
         ('LN-000000000000000000000035909-2', '2026-11-21 00:00:00'::timestamp, 60000, 'regular', '2026-11-21 00:00:00'::timestamp),
         ('LN-000000000000000000000035909-2', '2026-11-28 00:00:00'::timestamp, 60000, 'regular', '2026-11-28 00:00:00'::timestamp),
         ('LN-00000000000000000000000359012', '2026-10-01 00:00:00'::timestamp, 84000, 'regular', '2026-10-01 00:00:00'::timestamp),
         ('LN-00000000000000000000000359012', '2026-10-08 00:00:00'::timestamp, 84000, 'regular', '2026-10-08 00:00:00'::timestamp),
         ('LN-00000000000000000000000359012', '2026-10-15 00:00:00'::timestamp, 84000, 'regular', '2026-10-15 00:00:00'::timestamp),
         ('LN-00000000000000000000000359012', '2026-10-22 00:00:00'::timestamp, 84000, 'regular', '2026-10-22 00:00:00'::timestamp),
         ('LN-00000000000000000000000359012', '2026-10-29 00:00:00'::timestamp, 84000, 'regular', '2026-10-29 00:00:00'::timestamp),
         ('LN-00000000000000000000000359012', '2026-11-05 00:00:00'::timestamp, 84000, 'regular', '2026-11-05 00:00:00'::timestamp),
         ('LN-00000000000000000000000359012', '2026-11-12 00:00:00'::timestamp, 84000, 'regular', '2026-11-12 00:00:00'::timestamp),
         ('LN-00000000000000000000000359012', '2026-11-19 00:00:00'::timestamp, 84000, 'regular', '2026-11-19 00:00:00'::timestamp),
         ('LN-00000000000000000000000359012', '2026-11-26 00:00:00'::timestamp, 84000, 'regular', '2026-11-26 00:00:00'::timestamp),
         ('LN-00000000000000000000000035901', '2026-10-19 00:00:00'::timestamp, 48000, 'regular', '2026-10-19 00:00:00'::timestamp),
         ('LN-00000000000000000000000035901', '2026-10-26 00:00:00'::timestamp, 48000, 'regular', '2026-10-26 00:00:00'::timestamp),
         ('LN-00000000000000000000000035901', '2026-11-02 00:00:00'::timestamp, 48000, 'regular', '2026-11-02 00:00:00'::timestamp),
         ('LN-00000000000000000000000035901', '2026-11-09 00:00:00'::timestamp, 48000, 'regular', '2026-11-09 00:00:00'::timestamp),
         ('LN-00000000000000000000000035901', '2026-11-16 00:00:00'::timestamp, 48000, 'regular', '2026-11-16 00:00:00'::timestamp),
         ('LN-00000000000000000000000035901', '2026-11-23 00:00:00'::timestamp, 48000, 'regular', '2026-11-23 00:00:00'::timestamp),
         ('LN-00000000000000000000000035902', '2026-10-26 00:00:00'::timestamp, 36000, 'regular', '2026-10-26 00:00:00'::timestamp),
         ('LN-00000000000000000000000035902', '2026-11-02 00:00:00'::timestamp, 36000, 'regular', '2026-11-02 00:00:00'::timestamp),
         ('LN-00000000000000000000000035902', '2026-11-09 00:00:00'::timestamp, 36000, 'regular', '2026-11-09 00:00:00'::timestamp),
         ('LN-00000000000000000000000035902', '2026-11-16 00:00:00'::timestamp, 36000, 'regular', '2026-11-16 00:00:00'::timestamp),
         ('LN-00000000000000000000000035902', '2026-11-23 00:00:00'::timestamp, 36000, 'regular', '2026-11-23 00:00:00'::timestamp),
         ('LN-00000000000000000000000035903', '2026-10-26 00:00:00'::timestamp, 24000, 'regular', '2026-10-26 00:00:00'::timestamp),
         ('LN-00000000000000000000000035903', '2026-11-02 00:00:00'::timestamp, 24000, 'regular', '2026-11-02 00:00:00'::timestamp),
         ('LN-00000000000000000000000035903', '2026-11-09 00:00:00'::timestamp, 24000, 'regular', '2026-11-09 00:00:00'::timestamp),
         ('LN-00000000000000000000000035903', '2026-11-16 00:00:00'::timestamp, 24000, 'regular', '2026-11-16 00:00:00'::timestamp),
         ('LN-00000000000000000000000035903', '2026-11-23 00:00:00'::timestamp, 24000, 'regular', '2026-11-23 00:00:00'::timestamp),
         ('LN-00000000000000000000000035910', '2026-11-27 00:00:00'::timestamp, 48000, 'regular', '2026-11-27 00:00:00'::timestamp)
   ) AS migrated (folio, expected, amount, type, paid_at)
   INNER JOIN loans ON loans.folio = migrated.folio
   INNER JOIN payments ON payments.loan_id = loans.id AND payments.expected_payment_date = migrated.expected;
