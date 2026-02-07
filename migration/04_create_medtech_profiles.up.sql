CREATE TABLE medtech_profiles (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    rate_per_minute DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    specialties JSON DEFAULT NULL,
    availability ENUM('available', 'busy', 'offline') NOT NULL DEFAULT 'offline',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_medtech_profiles_user_id (user_id),
    INDEX idx_medtech_profiles_availability (availability),
    CONSTRAINT fk_medtech_profiles_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
