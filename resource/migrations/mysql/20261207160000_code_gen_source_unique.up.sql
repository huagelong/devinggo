UPDATE code_gen_tables SET source = 'default' WHERE source = '';
ALTER TABLE code_gen_tables
    DROP INDEX table_name,
    ADD UNIQUE INDEX code_gen_tables_source_table_name_key (source, table_name);
