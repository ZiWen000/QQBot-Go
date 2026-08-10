create database if not exists qq_bot
    default character set utf8mb4
    default collate utf8mb4_unicode_ci;

use qq_bot;

create table if not exists message (
    id bigint primary key auto_increment,
    self_id varchar(64) not null comment '当前登录的QQ账号，也就是Bot账号',
    message_id varchar(128) not null comment 'OneBot消息ID',
    message_seq varchar(128) null comment '消息序号，历史分页可能用到',
    message_type varchar(32) not null comment 'private/group',
    group_id varchar(64) null comment '群号，私聊为空',
    user_id varchar(64) not null comment '发送者QQ号',
    target_id varchar(64) not null comment '私聊时为对方QQ号，群聊时为群号',
    sender_nickname varchar(128) null comment '发送者昵称',
    raw_message text null comment 'OneBot原始消息文本',
    message_text text null comment '提取后的纯文本，第一阶段可以等于raw_message',
    raw_event longtext not null comment '完整原始消息JSON',
    message_time datetime not null comment '消息发生时间',
    source_type varchar(32) not null comment 'history/event',
    created_at datetime not null default current_timestamp,
    unique key uk_self_message (self_id, message_id),
    key idx_private_target_time (self_id, target_id, message_time),
    key idx_group_time (self_id, group_id, message_time),
    key idx_user_time (self_id, user_id, message_time)
) engine=InnoDB default charset=utf8mb4;

create table if not exists bot_reply_log (
    id bigint primary key auto_increment,
    self_id varchar(64) not null comment '当前登录QQ账号',
    trigger_message_id varchar(128) not null comment '触发回复的OneBot消息ID',
    message_type varchar(32) not null comment 'private/group',
    group_id varchar(64) null comment '群号，私聊为空',
    user_id varchar(64) not null comment '触发回复的用户QQ号',
    reply_mode varchar(32) not null comment 'private/group_at/all',
    status varchar(32) not null comment 'pending/success/failed/rate_limited',
    request_text text null,
    reply_text text null,
    error_message text null,
    duration_ms bigint not null default 0,
    created_at datetime not null default current_timestamp,
    key idx_bot_reply_trigger (self_id, trigger_message_id),
    key idx_bot_reply_created (created_at)
) engine=InnoDB default charset=utf8mb4;

create table if not exists llm_call_log (
    id bigint primary key auto_increment,
    self_id varchar(64) not null,
    trigger_message_id varchar(128) not null,
    message_type varchar(32) not null,
    group_id varchar(64) null,
    user_id varchar(64) not null,
    model varchar(128) not null,
    context_count int not null default 0,
    status varchar(32) not null comment 'success/failed',
    prompt_tokens int not null default 0,
    completion_tokens int not null default 0,
    duration_ms bigint not null default 0,
    error_message text null,
    created_at datetime not null default current_timestamp,
    key idx_llm_trigger (self_id, trigger_message_id),
    key idx_llm_created (created_at)
) engine=InnoDB default charset=utf8mb4;

create table if not exists operation_audit_log (
    id bigint primary key auto_increment,
    action varchar(64) not null,
    actor varchar(128) not null,
    detail varchar(512) not null,
    created_at datetime not null default current_timestamp,
    key idx_operation_created (created_at)
) engine=InnoDB default charset=utf8mb4;
