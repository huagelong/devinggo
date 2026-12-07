CREATE TABLE system_runtime_queue_stats (
    queue_name VARCHAR(96) NOT NULL,
    stat_day INTEGER NOT NULL,
    processed BIGINT NOT NULL,
    failed BIGINT NOT NULL,
    PRIMARY KEY (queue_name, stat_day)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE INDEX runtime_queue_stats_day_idx ON system_runtime_queue_stats (stat_day);

CREATE TABLE system_runtime_queue_worker (
    worker_id VARCHAR(64) PRIMARY KEY,
    host_name VARCHAR(255) NOT NULL,
    pid BIGINT NOT NULL,
    concurrency INTEGER NOT NULL,
    queues TEXT NOT NULL,
    started_at BIGINT NOT NULL,
    lease_until BIGINT NOT NULL,
    active_count INTEGER NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE INDEX runtime_queue_worker_lease_idx ON system_runtime_queue_worker (lease_until);
