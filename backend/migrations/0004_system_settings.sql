-- 站点运行参数（键值存储）
CREATE TABLE IF NOT EXISTS system_settings (
    setting_key varchar(64) NOT NULL,
    value text NOT NULL,
    updated_at datetime(3) NOT NULL,
    PRIMARY KEY (setting_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
