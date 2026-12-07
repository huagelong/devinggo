UPDATE code_gen_tables SET source = 'default' WHERE source = '';
ALTER TABLE code_gen_tables
    DROP CONSTRAINT code_gen_tables_table_name_key,
    ADD CONSTRAINT code_gen_tables_source_table_name_key UNIQUE (source, table_name);
