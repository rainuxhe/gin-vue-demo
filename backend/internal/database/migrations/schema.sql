-- Users table
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    nickname VARCHAR(100),
    email VARCHAR(100),
    group_id BIGINT NOT NULL,
    is_active BOOLEAN DEFAULT true,
    is_admin BOOLEAN DEFAULT false,
    is_group_admin BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- User groups table
CREATE TABLE IF NOT EXISTS user_groups (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    description VARCHAR(255),
    domain VARCHAR(255),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Insert admin user group first, then default user group
INSERT INTO user_groups (name, description, is_active) 
SELECT 'admin', '管理员组', true 
WHERE NOT EXISTS (SELECT 1 FROM user_groups WHERE name = 'admin');

INSERT INTO user_groups (name, description, is_active) 
SELECT 'default', '默认用户组', true 
WHERE NOT EXISTS (SELECT 1 FROM user_groups WHERE name = 'default');

-- Domains table
CREATE TABLE IF NOT EXISTS domains (
    id BIGSERIAL PRIMARY KEY,
    domain VARCHAR(255) NOT NULL UNIQUE,
    is_active BOOLEAN DEFAULT true,
    is_default BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Short links table
CREATE TABLE IF NOT EXISTS short_links (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(20) NOT NULL UNIQUE,
    target_url VARCHAR(2048) NOT NULL,
    title VARCHAR(255),
    description VARCHAR(500),
    group_id BIGINT NOT NULL,
    domain_id BIGINT,
    created_by BIGINT NOT NULL,
    is_active BOOLEAN DEFAULT true,
    expires_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    visit_count BIGINT DEFAULT 0,
    CONSTRAINT idx_unique_target_url_group UNIQUE (target_url, group_id)
);

-- Visit logs table
CREATE TABLE IF NOT EXISTS visit_logs (
    id BIGSERIAL PRIMARY KEY,
    short_link_id BIGINT NOT NULL,
    ip_address VARCHAR(45),
    user_agent VARCHAR(500),
    referer VARCHAR(500),
    country VARCHAR(100),
    city VARCHAR(100),
    device_type VARCHAR(50),
    browser VARCHAR(50),
    os VARCHAR(50),
    visited_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- DB cache table (for caching when Redis is disabled)
CREATE UNLOGGED TABLE IF NOT EXISTS db_cache (
    id BIGSERIAL PRIMARY KEY,
    cached_key VARCHAR(255) NOT NULL UNIQUE,
    cached_value VARCHAR(1000) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expired_at TIMESTAMP WITH TIME ZONE
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_users_group_id ON users (group_id);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users (deleted_at);
CREATE INDEX IF NOT EXISTS idx_user_groups_deleted_at ON user_groups (deleted_at);
CREATE INDEX IF NOT EXISTS idx_domains_deleted_at ON domains (deleted_at);
CREATE INDEX IF NOT EXISTS idx_short_links_group_id ON short_links (group_id);
CREATE INDEX IF NOT EXISTS idx_short_links_created_by ON short_links (created_by);
CREATE INDEX IF NOT EXISTS idx_short_links_deleted_at ON short_links (deleted_at);
CREATE INDEX IF NOT EXISTS idx_visit_logs_short_link_id ON visit_logs (short_link_id);
CREATE INDEX IF NOT EXISTS idx_visit_logs_visited_at ON visit_logs (visited_at);