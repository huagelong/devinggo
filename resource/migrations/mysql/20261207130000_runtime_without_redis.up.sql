CREATE TABLE system_runtime_session (
    session_id VARCHAR(128) PRIMARY KEY,
    session_data LONGTEXT NOT NULL,
    expires_at BIGINT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE INDEX runtime_session_expiry_idx ON system_runtime_session (expires_at);

CREATE TABLE system_runtime_token (
    token_key VARCHAR(64) PRIMARY KEY,
    app_id VARCHAR(128) NOT NULL,
    user_id BIGINT NOT NULL,
    expires_at BIGINT NOT NULL,
    refreshed_at BIGINT NOT NULL,
    refresh_count BIGINT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE INDEX runtime_token_identity_idx ON system_runtime_token (app_id, user_id, expires_at);
CREATE INDEX runtime_token_expiry_idx ON system_runtime_token (expires_at);

CREATE TABLE system_runtime_token_owner (
    app_id VARCHAR(128) NOT NULL,
    user_id BIGINT NOT NULL,
    PRIMARY KEY (app_id, user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;

CREATE TABLE system_runtime_job (
    queue_name VARCHAR(96) NOT NULL,
    job_id VARCHAR(128) NOT NULL,
    task_type VARCHAR(128) NOT NULL,
    payload LONGTEXT NOT NULL,
    status VARCHAR(16) NOT NULL,
    created_at BIGINT NOT NULL,
    available_at BIGINT NOT NULL,
    lease_until BIGINT NOT NULL,
    lease_owner VARCHAR(64) NOT NULL,
    attempts INTEGER NOT NULL,
    max_retry INTEGER NOT NULL,
    timeout_ms BIGINT NOT NULL,
    deadline_at BIGINT NOT NULL,
    retention_ms BIGINT NOT NULL,
    finished_at BIGINT NOT NULL,
    expires_at BIGINT NOT NULL,
    last_error LONGTEXT NOT NULL,
    dedup_key VARCHAR(64),
    dedup_until BIGINT NOT NULL,
    PRIMARY KEY (queue_name, job_id),
    UNIQUE (dedup_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE INDEX runtime_job_claim_idx ON system_runtime_job (status, available_at);
CREATE INDEX runtime_job_lease_idx ON system_runtime_job (status, lease_until);
CREATE INDEX runtime_job_expiry_idx ON system_runtime_job (expires_at);

CREATE TABLE system_runtime_schedule (
    cron_id BIGINT PRIMARY KEY,
    scheduled_at BIGINT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;

CREATE TABLE system_runtime_ws_node (
    node_id VARCHAR(96) PRIMARY KEY,
    expires_at BIGINT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE INDEX runtime_ws_node_expiry_idx ON system_runtime_ws_node (expires_at);

CREATE TABLE system_runtime_ws_socket (
    socket_id VARCHAR(128) PRIMARY KEY,
    node_id VARCHAR(96) NOT NULL,
    app_id VARCHAR(128) NOT NULL,
    user_id VARCHAR(128) NOT NULL,
    heartbeat_at BIGINT NOT NULL,
    disconnect_until BIGINT NOT NULL,
    FOREIGN KEY (node_id) REFERENCES system_runtime_ws_node(node_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE INDEX runtime_ws_socket_node_idx ON system_runtime_ws_socket (node_id);
CREATE INDEX runtime_ws_socket_user_idx ON system_runtime_ws_socket (user_id);

CREATE TABLE system_runtime_ws_member (
    socket_id VARCHAR(128) NOT NULL,
    channel_name VARCHAR(255) NOT NULL,
    member_id VARCHAR(128) NOT NULL,
    member_data LONGTEXT NOT NULL,
    PRIMARY KEY (socket_id, channel_name),
    FOREIGN KEY (socket_id) REFERENCES system_runtime_ws_socket(socket_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE INDEX runtime_ws_member_channel_idx ON system_runtime_ws_member (channel_name, member_id);

CREATE TABLE system_runtime_ws_event (
    event_id VARCHAR(64) PRIMARY KEY,
    node_id VARCHAR(96) NOT NULL,
    payload LONGTEXT NOT NULL,
    queued_at BIGINT NOT NULL,
    expires_at BIGINT NOT NULL,
    FOREIGN KEY (node_id) REFERENCES system_runtime_ws_node(node_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE INDEX runtime_ws_event_node_idx ON system_runtime_ws_event (node_id, queued_at, event_id);
CREATE INDEX runtime_ws_event_expiry_idx ON system_runtime_ws_event (expires_at);

CREATE TABLE system_runtime_cache (
    cache_key VARCHAR(64) PRIMARY KEY,
    key_name VARCHAR(512) NOT NULL,
    cache_data LONGTEXT NOT NULL,
    expires_at BIGINT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE INDEX runtime_cache_expiry_idx ON system_runtime_cache (expires_at);

CREATE TABLE system_runtime_cache_tag (
    cache_key VARCHAR(64) NOT NULL,
    tag_name VARCHAR(128) NOT NULL,
    PRIMARY KEY (cache_key, tag_name),
    FOREIGN KEY (cache_key) REFERENCES system_runtime_cache(cache_key) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE INDEX runtime_cache_tag_idx ON system_runtime_cache_tag (tag_name);
