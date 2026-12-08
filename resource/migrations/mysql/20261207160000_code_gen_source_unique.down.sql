ALTER TABLE code_gen_tables
    ADD UNIQUE INDEX table_name (table_name),
    DROP INDEX code_gen_tables_source_table_name_key;
