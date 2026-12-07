CREATE TABLE system_runtime_ws_secret (
    channel_key VARCHAR(64) PRIMARY KEY,
    secret_value VARCHAR(255) NOT NULL,
    expires_at BIGINT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE INDEX runtime_ws_secret_expiry_idx ON system_runtime_ws_secret (expires_at);
