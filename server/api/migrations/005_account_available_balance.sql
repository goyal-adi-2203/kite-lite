ALTER TABLE accounts
    ADD COLUMN available_balance DECIMAL(20, 8) NOT NULL DEFAULT 0.00000000
    AFTER currency;

UPDATE accounts a
SET available_balance = (
    SELECT COALESCE(SUM(cle.amount), 0)
    FROM cash_ledger_entries cle
    WHERE cle.account_id = a.id
      AND cle.currency = a.currency
);
