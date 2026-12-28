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
