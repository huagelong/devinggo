ALTER TABLE code_gen_tables RENAME TO code_gen_tables_old;

CREATE TABLE code_gen_tables (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    table_name VARCHAR(100) NOT NULL,
    table_comment VARCHAR(500) NOT NULL DEFAULT '',
    remark VARCHAR(500),
    module_name VARCHAR(50),
    belong_menu_id BIGINT,
    type VARCHAR(20) NOT NULL DEFAULT 'single',
    menu_name VARCHAR(100),
    component_type SMALLINT NOT NULL DEFAULT 1,
    tpl_type VARCHAR(50) NOT NULL DEFAULT 'default',
    tree_id VARCHAR(50),
    tree_parent_id VARCHAR(50),
    tree_name VARCHAR(50),
    tag_id VARCHAR(100),
    tag_name VARCHAR(100),
    tag_view_name VARCHAR(50),
    generate_menus VARCHAR(500),
    options TEXT,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME,
    created_by BIGINT,
    updated_by BIGINT,
    status SMALLINT NOT NULL DEFAULT 1,
    sort SMALLINT NOT NULL DEFAULT 0,
    source VARCHAR(100) NOT NULL DEFAULT 'default',
    UNIQUE (source, table_name)
);
INSERT INTO code_gen_tables (
    id, table_name, table_comment, remark, module_name, belong_menu_id, type, menu_name,
    component_type, tpl_type, tree_id, tree_parent_id, tree_name, tag_id, tag_name,
    tag_view_name, generate_menus, options, created_at, updated_at, deleted_at,
    created_by, updated_by, status, sort, source
)
SELECT
    id, table_name, table_comment, remark, module_name, belong_menu_id, type, menu_name,
    component_type, tpl_type, tree_id, tree_parent_id, tree_name, tag_id, tag_name,
    tag_view_name, generate_menus, options, created_at, updated_at, deleted_at,
    created_by, updated_by, status, sort, COALESCE(NULLIF(source, ''), 'default')
FROM code_gen_tables_old;

UPDATE sqlite_sequence
SET seq = MAX(seq, COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'code_gen_tables_old'), 0))
WHERE name = 'code_gen_tables';

INSERT INTO sqlite_sequence (name, seq)
SELECT 'code_gen_tables', seq FROM sqlite_sequence
WHERE name = 'code_gen_tables_old'
    AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'code_gen_tables');

DROP TABLE code_gen_tables_old;
