/* sql-formatter-disable */
-- Interest the migrated loans were granted with (weekly, 13 payments, 56%): it is created
-- inactive, so only the loans use it & it is not offered to new ones
INSERT INTO
   settings (id, slug, VALUE, unit, status_id)
VALUES
   (
      '6f1c2a9e-3b47-4d58-9a10-7c5e8d2b4f31',
      'weekly_loan_rate_13',
      56000,
      'percentage',
      'db1ef621-4005-486b-a7a8-ad13d6ef00a9'
   ) ON CONFLICT (id) DO NOTHING;
