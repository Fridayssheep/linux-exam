-- 新赛事数据库。旧版数据不做迁移。
CREATE TABLE `user` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `username` VARCHAR(20) NOT NULL,
  `passcode_hash` VARCHAR(255) NOT NULL,
  `created_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `container` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `container_id` CHAR(36) NOT NULL,
  `docker_id` VARCHAR(64) NULL,
  `docker_name` VARCHAR(64) NOT NULL,
  `tier` ENUM('basic','advanced') NOT NULL,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `status` ENUM('creating','running','resetting','stopped','error','disabled') NOT NULL DEFAULT 'creating',
  `token_hash` CHAR(64) NOT NULL,
  `cpus` DECIMAL(4,2) NOT NULL,
  `memory_mb` INT UNSIGNED NOT NULL,
  `pids_limit` INT UNSIGNED NOT NULL,
  `last_error` TEXT NULL,
  `last_seen_at` TIMESTAMP(3) NULL,
  `created_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_container_id` (`container_id`),
  UNIQUE KEY `uk_docker_name` (`docker_name`),
  UNIQUE KEY `uk_user_tier` (`user_id`,`tier`),
  KEY `idx_status` (`status`),
  CONSTRAINT `fk_container_user` FOREIGN KEY (`user_id`) REFERENCES `user` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `submission` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `question_id` BIGINT NOT NULL,
  `container_id` CHAR(36) NULL,
  `created_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_question` (`user_id`,`question_id`),
  KEY `idx_question` (`question_id`),
  CONSTRAINT `fk_submission_user` FOREIGN KEY (`user_id`) REFERENCES `user` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `setting` (
  `k` VARCHAR(64) NOT NULL,
  `v` VARCHAR(255) NOT NULL,
  `updated_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`k`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;