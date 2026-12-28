-- Channel (megagroup / broadcast) storage

CREATE TABLE IF NOT EXISTS `channels` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `creator_user_id` bigint(20) NOT NULL DEFAULT '0',
  `access_hash` bigint(20) NOT NULL DEFAULT '0',
  `title` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `about` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `photo_id` bigint(20) NOT NULL DEFAULT '0',
  `megagroup` tinyint(1) NOT NULL DEFAULT '0',
  `broadcast` tinyint(1) NOT NULL DEFAULT '0',
  `username` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `usernames` varchar(1024) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `hidden_prehistory` tinyint(1) NOT NULL DEFAULT '0',
  `default_banned_rights` bigint(20) NOT NULL DEFAULT '0',
  `slowmode_seconds` int(11) NOT NULL DEFAULT '0',
  `join_request` tinyint(1) NOT NULL DEFAULT '0',
  `join_to_send` tinyint(1) NOT NULL DEFAULT '0',
  `signatures` tinyint(1) NOT NULL DEFAULT '0',
  `participants_hidden` tinyint(1) NOT NULL DEFAULT '0',
  `migrated_from_chat_id` bigint(20) DEFAULT NULL,
  `migrated_from_max_id` int(11) NOT NULL DEFAULT '0',
  `available_min_id` int(11) NOT NULL DEFAULT '0',
  `ttl_period` int(11) NOT NULL DEFAULT '0',
  `noforwards` tinyint(1) NOT NULL DEFAULT '0',
  `deactivated` tinyint(1) NOT NULL DEFAULT '0',
  `participant_count` int(11) NOT NULL DEFAULT '0',
  `version` int(11) NOT NULL DEFAULT '1',
  `date` bigint(20) NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_migrated_from_chat_id` (`migrated_from_chat_id`),
  KEY `idx_creator_date` (`creator_user_id`, `date`)
) ENGINE=InnoDB AUTO_INCREMENT=1073741824 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `channel_participants` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `channel_id` bigint(20) NOT NULL,
  `user_id` bigint(20) NOT NULL,
  `participant_type` int(11) NOT NULL DEFAULT '0',
  `admin_rights` bigint(20) NOT NULL DEFAULT '0',
  `banned_rights` bigint(20) NOT NULL DEFAULT '0',
  `joined_at` bigint(20) NOT NULL DEFAULT '0',
  `available_min_id` int(11) NOT NULL DEFAULT '0',
  `left_at` bigint(20) NOT NULL DEFAULT '0',
  `kicked_at` bigint(20) NOT NULL DEFAULT '0',
  `inviter_user_id` bigint(20) NOT NULL DEFAULT '0',
  `is_bot` tinyint(1) NOT NULL DEFAULT '0',
  `rank` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `state` int(11) NOT NULL DEFAULT '0',
  `date2` bigint(20) NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_channel_user` (`channel_id`, `user_id`),
  KEY `idx_user_state` (`user_id`, `state`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `channel_join_requests` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `channel_id` bigint(20) NOT NULL,
  `user_id` bigint(20) NOT NULL,
  `invite_id` bigint(20) NOT NULL DEFAULT '0',
  `state` int(11) NOT NULL DEFAULT '0',
  `date2` bigint(20) NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_channel_user` (`channel_id`, `user_id`),
  KEY `idx_channel_state` (`channel_id`, `state`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `channel_pts` (
  `channel_id` bigint(20) NOT NULL,
  `pts` int(11) NOT NULL DEFAULT '0',
  `qts` int(11) NOT NULL DEFAULT '0',
  `seq` int(11) NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`channel_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `channel_pts_updates` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `channel_id` bigint(20) NOT NULL,
  `pts` int(11) NOT NULL DEFAULT '0',
  `pts_count` int(11) NOT NULL DEFAULT '0',
  `update_type` int(11) NOT NULL DEFAULT '0',
  `update_data` json DEFAULT NULL,
  `date2` bigint(20) NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_channel_pts` (`channel_id`, `pts`, `id`),
  KEY `idx_channel_date` (`channel_id`, `date2`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `channel_messages` (
  `channel_id` bigint(20) NOT NULL,
  `id` int(11) NOT NULL,
  `pts` int(11) NOT NULL DEFAULT '0',
  `sender_user_id` bigint(20) NOT NULL DEFAULT '0',
  `message_data` json DEFAULT NULL,
  `mentioned` tinyint(1) NOT NULL DEFAULT '0',
  `pinned` tinyint(1) NOT NULL DEFAULT '0',
  `replies` varchar(1024) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `reactions` varchar(1024) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `date2` bigint(20) NOT NULL DEFAULT '0',
  `ttl_period` int(11) NOT NULL DEFAULT '0',
  `deleted` tinyint(1) NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`channel_id`, `id`),
  KEY `idx_channel_pts` (`channel_id`, `pts`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `channel_invites` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `channel_id` bigint(20) NOT NULL,
  `admin_id` bigint(20) NOT NULL,
  `migrated_to_id` bigint(20) NOT NULL DEFAULT '0',
  `link` varchar(64) COLLATE utf8mb4_bin NOT NULL,
  `permanent` tinyint(1) NOT NULL DEFAULT '0',
  `revoked` tinyint(1) NOT NULL DEFAULT '0',
  `request_needed` tinyint(1) NOT NULL DEFAULT '0',
  `start_date` bigint(20) NOT NULL DEFAULT '0',
  `expire_date` bigint(20) NOT NULL DEFAULT '0',
  `usage_limit` int(11) NOT NULL DEFAULT '0',
  `usage2` int(11) NOT NULL DEFAULT '0',
  `requested` int(11) NOT NULL DEFAULT '0',
  `title` varchar(64) COLLATE utf8mb4_bin NOT NULL DEFAULT '',
  `date2` bigint(20) NOT NULL DEFAULT '0',
  `state` int(11) NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_channel_link` (`channel_id`, `link`),
  UNIQUE KEY `uk_link` (`link`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `channel_admin_log` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `channel_id` bigint(20) NOT NULL,
  `user_id` bigint(20) NOT NULL DEFAULT '0',
  `action_type` int(11) NOT NULL DEFAULT '0',
  `action_data` json DEFAULT NULL,
  `message_id` int(11) NOT NULL DEFAULT '0',
  `date2` bigint(20) NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_channel_date` (`channel_id`, `date2`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `channel_read_contents` (
  `channel_id` bigint(20) NOT NULL,
  `user_id` bigint(20) NOT NULL,
  `message_id` int(11) NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`channel_id`, `user_id`, `message_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `channel_read_mentions` (
  `channel_id` bigint(20) NOT NULL,
  `user_id` bigint(20) NOT NULL,
  `message_id` int(11) NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`channel_id`, `user_id`, `message_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Keep channel ids in the channel/megagroup peer-id range (>= 2^30).
-- Without this, positive chat ids and channel ids collide and dialogs are
-- misclassified as PEER_CHAT by mtproto.MakePeerDialogId/GetPeerUtilByPeerDialogId.
ALTER TABLE `channels` AUTO_INCREMENT = 1073741824;

-- Per-user read state for channel mentions.

CREATE TABLE IF NOT EXISTS `channel_read_mentions` (
  `channel_id` bigint(20) NOT NULL,
  `user_id` bigint(20) NOT NULL,
  `message_id` int(11) NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`channel_id`, `user_id`, `message_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Persistent channel pts update log for offline getChannelDifference sync.

CREATE TABLE IF NOT EXISTS `channel_pts_updates` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `channel_id` bigint(20) NOT NULL,
  `pts` int(11) NOT NULL DEFAULT '0',
  `pts_count` int(11) NOT NULL DEFAULT '0',
  `update_type` int(11) NOT NULL DEFAULT '0',
  `update_data` json DEFAULT NULL,
  `date2` bigint(20) NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_channel_pts` (`channel_id`, `pts`, `id`),
  KEY `idx_channel_date` (`channel_id`, `date2`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
