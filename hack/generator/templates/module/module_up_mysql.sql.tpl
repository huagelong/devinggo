-- Create {{.moduleName}} module tables
CREATE TABLE {{.moduleName}}_example (
    id BIGINT AUTO_INCREMENT PRIMARY KEY COMMENT 'ID',
    name VARCHAR(100) NOT NULL DEFAULT '' COMMENT 'name',
    description TEXT COMMENT 'description',
    status SMALLINT NOT NULL DEFAULT 1 COMMENT 'status 1=enabled,0=disabled',
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    deleted_at DATETIME(6),
    INDEX idx_{{.moduleName}}_example_status (status),
    INDEX idx_{{.moduleName}}_example_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin
  COMMENT='{{.moduleNameCap}} module example table';

-- Enable module
INSERT INTO system_modules(created_at, updated_at, created_by, updated_by, name, label, description, installed, status, deleted_at)
SELECT CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 1, 1, '{{.moduleName}}', '{{.moduleNameCap}} module', '{{.moduleNameCap}} module created by generator', 1, 1, NULL
WHERE NOT EXISTS (
    SELECT 1 FROM system_modules WHERE name = '{{.moduleName}}' AND deleted_at IS NULL
);
