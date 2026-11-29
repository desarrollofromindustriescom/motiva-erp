/* sql-formatter-disable */
-- Active loans: the grant date is a week before the first payment (the payments start a week
-- after the loan is granted), resolved by the root user. The way it was handed over is not known,
-- so every loan is registered as cash. Folios keep the ones of the previous system, the loans that
-- didn't have one follow them in the order they were granted.
INSERT INTO
   loans (
      folio,
      request_date,
      resolution_date,
      amount,
      type,
      no_payments,
      rate_settings_id,
      request_user_id,
      resolution_user_id,
      payment,
      status_id
   )
SELECT
   migrated.folio,
   migrated.granted,
   migrated.granted,
   migrated.amount,
   'weekly'::loan_type,
   13,
   '6f1c2a9e-3b47-4d58-9a10-7c5e8d2b4f31'::uuid,
   borrowers.id,
   admin.id,
   'cash'::loan_payment_method,
   '9e150222-2e27-464d-9356-f4e2515d5755'::uuid
FROM
   (
      VALUES
         ('LN-000000000000000000000035909-2', '2026-09-19 00:00:00'::timestamp, 500000, 'mduran.9132b'),
         ('LN-00000000000000000000000359012', '2026-09-24 00:00:00'::timestamp, 700000, 'gtesi.8732b'),
         ('LN-00000000000000000000000035901', '2026-10-12 00:00:00'::timestamp, 400000, 'gnatividad.3950b'),
         ('LN-00000000000000000000000035902', '2026-10-19 00:00:00'::timestamp, 300000, 'rramon.1167b'),
         ('LN-00000000000000000000000035903', '2026-10-19 00:00:00'::timestamp, 200000, 'agonzales.3368b'),
         ('LN-00000000000000000000000035910', '2026-11-20 00:00:00'::timestamp, 400000, 'mduran.9132b'),
         ('LN-00000000000000000000000035911', '2026-11-24 00:00:00'::timestamp, 1000000, 'avargas.1840b'),
         ('LN-00000000000000000000000035912', '2026-11-26 00:00:00'::timestamp, 250000, 'agonzales.3368b')
   ) AS migrated (folio, granted, amount, username)
   INNER JOIN users AS borrowers ON borrowers.username = migrated.username
   CROSS JOIN users AS admin
WHERE
   admin.username = 'root' ON CONFLICT (folio) DO NOTHING;

-- The next folios continue after the ones of the previous system
SELECT setval('loans_folio_seq', 35912);
