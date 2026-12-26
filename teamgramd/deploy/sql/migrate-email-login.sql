-- Allow email addresses to be used as the login identifier in users.phone.
ALTER TABLE `users` MODIFY COLUMN `phone` varchar(190) COLLATE utf8mb4_unicode_ci NOT NULL;
