ALTER TABLE code_gen_tables
    ADD CONSTRAINT code_gen_tables_table_name_key UNIQUE (table_name),
    DROP CONSTRAINT code_gen_tables_source_table_name_key;
