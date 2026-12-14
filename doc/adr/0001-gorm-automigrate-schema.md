# Schema applied by GORM AutoMigrate, no DDL snapshot

The repo keeps no hand-written DDL snapshot (`schema.sql` / `alter_ddl.sql`); table shape lives in
the GORM model structs and is applied with `AutoMigrate` at startup. The default workflow expects a
visible schema record, and this trades that away deliberately: dtc is a single-user local service
whose database is created from scratch on first run, so a second hand-maintained copy of the schema
would only drift from the structs.

Considered options: an embedded `schema.sql` executed on boot, keeping the schema readable without
replaying Go code, rejected because every column change would then need the struct and the SQL kept
in step by hand, and SQLite's limited `ALTER TABLE` makes replaying increments fragile.

Consequence: `AutoMigrate` does not rename or drop columns, so a rename is a new column plus a data
copy in application code, and the schema an agent reads is the model struct.
