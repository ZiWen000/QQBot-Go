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
    source_type varchar(32) not null comment 'history/event，第一阶段历史同步为history',
    created_at datetime not null default current_timestamp,
    unique key uk_self_message (self_id, message_id),
    key idx_private_target_time (self_id, target_id, message_time),
    key idx_group_time (self_id, group_id, message_time),
    key idx_user_time (self_id, user_id, message_time)
) engine=InnoDB default charset=utf8mb4;
