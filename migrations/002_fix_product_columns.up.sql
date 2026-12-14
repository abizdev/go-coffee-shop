BEGIN;

ALTER TABLE products RENAME COLUMN desctiption TO description;
UPDATE products SET description = '' WHERE description IS NULL;
ALTER TABLE products ALTER COLUMN name SET NOT NULL;
ALTER TABLE products ALTER COLUMN description SET DEFAULT '';
ALTER TABLE products ALTER COLUMN description SET NOT NULL;

COMMIT;