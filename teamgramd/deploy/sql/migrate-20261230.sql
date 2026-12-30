-- Langpack storage

CREATE TABLE IF NOT EXISTS `langpack_packs` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `lang_pack` varchar(32) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `lang_code` varchar(32) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `version` int(11) NOT NULL DEFAULT '0',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_lang_pack_code` (`lang_pack`, `lang_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `langpack_strings` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `lang_pack` varchar(32) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `lang_code` varchar(32) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `string_key` varchar(255) COLLATE utf8mb4_bin NOT NULL DEFAULT '',
  `string_type` tinyint(4) NOT NULL DEFAULT '0' COMMENT '0: string, 1: pluralized, 2: deleted',
  `value` mediumtext COLLATE utf8mb4_unicode_ci NOT NULL,
  `zero_value` mediumtext COLLATE utf8mb4_unicode_ci NOT NULL,
  `one_value` mediumtext COLLATE utf8mb4_unicode_ci NOT NULL,
  `two_value` mediumtext COLLATE utf8mb4_unicode_ci NOT NULL,
  `few_value` mediumtext COLLATE utf8mb4_unicode_ci NOT NULL,
  `many_value` mediumtext COLLATE utf8mb4_unicode_ci NOT NULL,
  `other_value` mediumtext COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_lang_key` (`lang_pack`, `lang_code`, `string_key`),
  KEY `idx_lang_pack_code` (`lang_pack`, `lang_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
