-- Flow MCP Server - Database Schema
-- Run this script to create all required tables

-- API Events (Audit Log)
IF OBJECT_ID('dbo.flow_api_events', 'U') IS NULL
CREATE TABLE dbo.flow_api_events (
    event_id      NVARCHAR(64)  NOT NULL PRIMARY KEY,
    occurred_at   DATETIME2     NOT NULL,
    event_type    NVARCHAR(128) NOT NULL,
    http_method   NVARCHAR(16)  NOT NULL,
    path          NVARCHAR(512) NOT NULL,
    artifact_type NVARCHAR(64),
    artifact_name NVARCHAR(255),
    run_id        NVARCHAR(64),
    auth_user     NVARCHAR(255),
    remote_addr   NVARCHAR(128),
    status_code   INT           NOT NULL,
    status        NVARCHAR(32)  NOT NULL,
    duration_ms   BIGINT        NOT NULL,
    error_message NVARCHAR(MAX),
    details_json  NVARCHAR(MAX)
);

-- API Users
IF OBJECT_ID('dbo.flow_api_users', 'U') IS NULL
CREATE TABLE dbo.flow_api_users (
    username      NVARCHAR(255) NOT NULL PRIMARY KEY,
    password_hash NVARCHAR(512) NOT NULL,
    permission    NVARCHAR(128) NOT NULL,
    is_active     BIT           NOT NULL DEFAULT 1,
    description   NVARCHAR(512),
    created_at    DATETIME2     NOT NULL,
    updated_at    DATETIME2     NOT NULL
);

-- API User Groups
IF OBJECT_ID('dbo.flow_api_groups', 'U') IS NULL
CREATE TABLE dbo.flow_api_groups (
    id          INT IDENTITY(1,1) PRIMARY KEY,
    name        NVARCHAR(128) NOT NULL UNIQUE,
    description NVARCHAR(512),
    created_at  DATETIME2     NOT NULL,
    updated_at  DATETIME2     NOT NULL
);

-- API User <-> Group Membership
IF OBJECT_ID('dbo.flow_api_user_groups', 'U') IS NULL
CREATE TABLE dbo.flow_api_user_groups (
    group_name NVARCHAR(128) NOT NULL,
    username   NVARCHAR(255) NOT NULL,
    added_at   DATETIME2     NOT NULL,
    CONSTRAINT PK_flow_api_user_groups PRIMARY KEY (group_name, username)
);

-- Pipeline Groups
IF OBJECT_ID('dbo.flow_pipeline_groups', 'U') IS NULL
CREATE TABLE dbo.flow_pipeline_groups (
    id           INT IDENTITY(1,1) PRIMARY KEY,
    name         NVARCHAR(128) NOT NULL UNIQUE,
    description  NVARCHAR(512),
    name_pattern NVARCHAR(255),
    created_at   DATETIME2     NOT NULL,
    updated_at   DATETIME2     NOT NULL
);

-- Pipeline <-> Pipeline Group Membership
IF OBJECT_ID('dbo.flow_pipeline_group_members', 'U') IS NULL
CREATE TABLE dbo.flow_pipeline_group_members (
    group_name    NVARCHAR(128) NOT NULL,
    pipeline_name NVARCHAR(255) NOT NULL,
    added_at      DATETIME2     NOT NULL,
    CONSTRAINT PK_flow_pipeline_group_members PRIMARY KEY (group_name, pipeline_name)
);

-- Pipeline ACLs
IF OBJECT_ID('dbo.flow_pipeline_acl', 'U') IS NULL
CREATE TABLE dbo.flow_pipeline_acl (
    id             INT IDENTITY(1,1) PRIMARY KEY,
    principal_type NVARCHAR(16)  NOT NULL,
    principal_name NVARCHAR(255) NOT NULL,
    target_type    NVARCHAR(32)  NOT NULL,
    target_name    NVARCHAR(255) NOT NULL,
    permissions    NVARCHAR(128) NOT NULL,
    effect         NVARCHAR(16)  NOT NULL DEFAULT 'allow',
    description    NVARCHAR(512),
    created_at     DATETIME2     NOT NULL,
    updated_at     DATETIME2     NOT NULL,
    CONSTRAINT UQ_flow_pipeline_acl_rule UNIQUE (principal_type, principal_name, target_type, target_name, effect)
);

-- Pipeline Runs (Master Record)
IF OBJECT_ID('dbo.pipeline_runs', 'U') IS NULL
CREATE TABLE dbo.pipeline_runs (
    run_id           NVARCHAR(64)  NOT NULL PRIMARY KEY,
    file_path        NVARCHAR(512),
    config_path      NVARCHAR(512),
    status           NVARCHAR(32)  NOT NULL,
    started_at       DATETIME2     NOT NULL,
    finished_at      DATETIME2     NOT NULL,
    duration_ms      BIGINT        NOT NULL,
    task_count       INT          NOT NULL,
    user_name        NVARCHAR(255),
    os_user_name     NVARCHAR(255),
    db_user_name     NVARCHAR(255),
    db_server        NVARCHAR(255),
    spid             BIGINT,
    application_name NVARCHAR(255),
    hostname         NVARCHAR(255),
    options_path     NVARCHAR(512),
    error_class      NVARCHAR(128),
    error_message    NVARCHAR(MAX)
);

-- Pipeline Events (Step-level telemetry)
IF OBJECT_ID('dbo.pipeline_events', 'U') IS NULL
CREATE TABLE dbo.pipeline_events (
    id               BIGINT IDENTITY(1,1) PRIMARY KEY,
    run_id           NVARCHAR(64)  NOT NULL,
    execution_id     NVARCHAR(64),
    sequence_num     BIGINT        NOT NULL,
    occurred_at      DATETIME2     NOT NULL,
    event_type       NVARCHAR(64)  NOT NULL,
    node_kind        NVARCHAR(64),
    node_id          NVARCHAR(255),
    status           NVARCHAR(64),
    user_name        NVARCHAR(255),
    os_user_name     NVARCHAR(255),
    db_user_name     NVARCHAR(255),
    db_server        NVARCHAR(255),
    spid             NVARCHAR(64),
    application_name NVARCHAR(255),
    hostname         NVARCHAR(255),
    options_path     NVARCHAR(512),
    error_message    NVARCHAR(MAX),
    rows_read        BIGINT,
    rows_written     BIGINT,
    rows_affected    BIGINT,
    node_output      NVARCHAR(MAX)
);

-- Distributed Locks
IF OBJECT_ID('dbo.flow_locks', 'U') IS NULL
CREATE TABLE dbo.flow_locks (
    lock_key    NVARCHAR(255) NOT NULL PRIMARY KEY,
    owner_id    NVARCHAR(128) NOT NULL,
    acquired_at DATETIME2     NOT NULL,
    expires_at  DATETIME2     NOT NULL
);

-- Templates
IF OBJECT_ID('dbo.flow_template_content', 'U') IS NULL
CREATE TABLE dbo.flow_template_content (
    ID          INT IDENTITY(1,1) PRIMARY KEY,
    Type        NVARCHAR(32)      NOT NULL,
    Name        NVARCHAR(255)    NOT NULL,
    Description NVARCHAR(MAX),
    TemplateXML NVARCHAR(MAX),
    CreatedBy   NVARCHAR(255)   NOT NULL,
    UpdatedBy   NVARCHAR(255)   NOT NULL,
    CreatedAt   DATETIME2        NOT NULL,
    UpdatedAt   DATETIME2        NOT NULL,
    CONSTRAINT UQ_flow_template_type_name_owner UNIQUE (Type, Name, CreatedBy)
);

-- JWT Token State
IF OBJECT_ID('dbo.flow_api_token_state', 'U') IS NULL
CREATE TABLE dbo.flow_api_token_state (
    jti        NVARCHAR(128) NOT NULL,
    token_kind NVARCHAR(32)  NOT NULL,
    expires_at DATETIME2     NOT NULL,
    created_at DATETIME2     NOT NULL,
    CONSTRAINT PK_flow_api_token_state PRIMARY KEY (jti, token_kind)
);

-- Create indexes for performance
IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'IX_pipeline_events_run_id_seq')
CREATE INDEX IX_pipeline_events_run_id_seq ON dbo.pipeline_events (run_id, sequence_num);

IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'IX_pipeline_events_occurred_at')
CREATE INDEX IX_pipeline_events_occurred_at ON dbo.pipeline_events (occurred_at);

IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'IX_pipeline_runs_status_started_at_desc')
CREATE INDEX IX_pipeline_runs_status_started_at_desc ON dbo.pipeline_runs (status, started_at DESC);

IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'IX_pipeline_runs_user_name_started_at')
CREATE INDEX IX_pipeline_runs_user_name_started_at ON dbo.pipeline_runs (user_name, started_at);

IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'IX_flow_api_events_occurred_at')
CREATE INDEX IX_flow_api_events_occurred_at ON dbo.flow_api_events (occurred_at);

IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'IX_flow_api_events_run_id')
CREATE INDEX IX_flow_api_events_run_id ON dbo.flow_api_events (run_id);

IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'IX_flow_locks_expires_at')
CREATE INDEX IX_flow_locks_expires_at ON dbo.flow_locks (expires_at);

IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'IX_flow_pipeline_acl_principal')
CREATE INDEX IX_flow_pipeline_acl_principal ON dbo.flow_pipeline_acl (principal_type, principal_name);

IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'IX_flow_pipeline_acl_target')
CREATE INDEX IX_flow_pipeline_acl_target ON dbo.flow_pipeline_acl (target_type, target_name);

IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'IX_flow_template_content_owner')
CREATE INDEX IX_flow_template_content_owner ON dbo.flow_template_content (CreatedBy, Type);

IF NOT EXISTS (SELECT * FROM sys.indexes WHERE name = 'IX_flow_api_token_state_exp')
CREATE INDEX IX_flow_api_token_state_exp ON dbo.flow_api_token_state (expires_at);