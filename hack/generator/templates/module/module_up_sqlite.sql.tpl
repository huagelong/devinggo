-- Create {{.moduleName}} module tables
CREATE TABLE {{.moduleName}}_example (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(100) NOT NULL DEFAULT '',
    description TEXT,
    status SMALLINT NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);
CREATE INDEX idx_{{.moduleName}}_example_status ON {{.moduleName}}_example(status);
CREATE INDEX idx_{{.moduleName}}_example_deleted_at ON {{.moduleName}}_example(deleted_at);

-- Enable module
INSERT INTO system_modules(created_at, updated_at, created_by, updated_by, name, label, description, installed, status, deleted_at)
SELECT CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 1, 1, '{{.moduleName}}', '{{.moduleNameCap}} module', '{{.moduleNameCap}} module created by generator', 1, 1, NULL
WHERE NOT EXISTS (
    SELECT 1 FROM system_modules WHERE name = '{{.moduleName}}' AND deleted_at IS NULL
);
