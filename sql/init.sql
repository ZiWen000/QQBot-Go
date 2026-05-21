create database if not exists qq_bot_platform
    default character set utf8mb4
    default collate utf8mb4_unicode_ci;

use qq_bot_platform;

create table if not exists message (
    id bigint primary key auto_increment,
    self_id varchar(64) not null comment '机器人qq号',
    message_id varchar(128) not null comment 'onebot消息id',
    message_type varchar(32) not null comment 'private/group',
    group_id varchar(64) null comment '群号',
    user_id varchar(64) not null comment '发送者qq号',
    sender_nickname varchar(128) null comment '发送者昵称',
    raw_message text null comment 'onebot原始消息文本',
    message_text text null comment '提取后的纯文本',
    raw_event longtext not null comment '完整onebot事件json',
    message_time datetime not null comment '消息发生时间',
    created_at datetime not null default current_timestamp,
    unique key uk_self_message (self_id, message_id),
    key idx_user_time (user_id, message_time),
    key idx_group_time (group_id, message_time)
) engine=InnoDB default charset=utf8mb4;
