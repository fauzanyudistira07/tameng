package database

import (
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"
)

// Migration represents a versioned, idempotent schema migration step.
type Migration struct {
	Version string
	Name    string
	Up      func(db *gorm.DB) error
}

// MigrationStatus reports whether a migration version has already been applied.
type MigrationStatus struct {
	Version   string
	Name      string
	Applied   bool
	AppliedAt *time.Time
}

const createSchemaMigrationsSQL = `CREATE TABLE IF NOT EXISTS schema_migrations (
	id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
	version VARCHAR(100) COLLATE utf8mb4_unicode_ci NOT NULL,
	name VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
	applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	PRIMARY KEY (id),
	UNIQUE KEY schema_migrations_version_unique (version)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`

// RegisteredMigrations returns all ordered schema migrations for TAMENG backend-go.
func RegisteredMigrations() []Migration {
	return []Migration{
		{
			Version: "0001",
			Name:    "create_core_auth_tables",
			Up: func(db *gorm.DB) error {
				return execDDLs(db,
					`CREATE TABLE IF NOT EXISTS roles (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						name VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						display_name VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						description TEXT COLLATE utf8mb4_unicode_ci,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						UNIQUE KEY roles_name_unique (name)
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS permissions (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						name VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						display_name VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						UNIQUE KEY permissions_name_unique (name)
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS permission_role (
						permission_id BIGINT UNSIGNED NOT NULL,
						role_id BIGINT UNSIGNED NOT NULL,
						PRIMARY KEY (permission_id, role_id),
						KEY permission_role_role_id_foreign (role_id),
						CONSTRAINT permission_role_permission_id_foreign FOREIGN KEY (permission_id) REFERENCES permissions (id) ON DELETE CASCADE,
						CONSTRAINT permission_role_role_id_foreign FOREIGN KEY (role_id) REFERENCES roles (id) ON DELETE CASCADE
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS users (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						name VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						username VARCHAR(100) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						email VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						phone VARCHAR(25) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						department VARCHAR(150) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						avatar_path VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						auth_provider VARCHAR(50) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'local',
						provider_id VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						email_verified_at TIMESTAMP NULL DEFAULT NULL,
						password VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						password_changed_at TIMESTAMP NULL DEFAULT NULL,
						status VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'active',
						failed_login_attempts TINYINT UNSIGNED NOT NULL DEFAULT '0',
						locked_until TIMESTAMP NULL DEFAULT NULL,
						two_factor_enabled TINYINT(1) NOT NULL DEFAULT '0',
						last_login_at TIMESTAMP NULL DEFAULT NULL,
						last_login_ip VARCHAR(45) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						created_by BIGINT UNSIGNED DEFAULT NULL,
						remember_token VARCHAR(100) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						deleted_at TIMESTAMP NULL DEFAULT NULL,
						role_id BIGINT UNSIGNED DEFAULT NULL,
						PRIMARY KEY (id),
						UNIQUE KEY users_email_unique (email),
						UNIQUE KEY users_username_unique (username),
						KEY users_created_by_foreign (created_by),
						KEY users_status_index (status),
						KEY users_role_id_foreign (role_id),
						CONSTRAINT users_created_by_foreign FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE SET NULL,
						CONSTRAINT users_role_id_foreign FOREIGN KEY (role_id) REFERENCES roles (id) ON DELETE SET NULL
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS user_preferences (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						user_id BIGINT UNSIGNED NOT NULL,
						alert_email TINYINT(1) NOT NULL DEFAULT '1',
						alert_telegram TINYINT(1) NOT NULL DEFAULT '0',
						telegram_chat_id VARCHAR(100) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						alert_min_severity VARCHAR(20) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'high',
						theme VARCHAR(20) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'dark',
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						UNIQUE KEY user_preferences_user_id_unique (user_id),
						CONSTRAINT user_preferences_user_id_foreign FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS password_histories (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						user_id BIGINT UNSIGNED NOT NULL,
						password VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						KEY password_histories_user_id_foreign (user_id),
						KEY password_histories_created_at_index (created_at),
						CONSTRAINT password_histories_user_id_foreign FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS password_reset_tokens (
						email VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						token VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (email)
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS authentication_logs (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						user_id BIGINT UNSIGNED DEFAULT NULL,
						email VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						ip_address VARCHAR(45) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						user_agent TEXT COLLATE utf8mb4_unicode_ci,
						status VARCHAR(30) COLLATE utf8mb4_unicode_ci NOT NULL,
						failure_reason VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						KEY authentication_logs_user_id_foreign (user_id),
						KEY authentication_logs_email_index (email),
						KEY authentication_logs_status_index (status),
						KEY authentication_logs_created_at_index (created_at),
						CONSTRAINT authentication_logs_user_id_foreign FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
				)
			},
		},
		{
			Version: "0002",
			Name:    "create_asset_and_policy_tables",
			Up: func(db *gorm.DB) error {
				return execDDLs(db,
					`CREATE TABLE IF NOT EXISTS projects (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						name VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						code VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						description TEXT COLLATE utf8mb4_unicode_ci,
						criticality VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'medium',
						status VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'active',
						owner_id BIGINT UNSIGNED DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						UNIQUE KEY projects_code_unique (code),
						KEY projects_owner_id_foreign (owner_id),
						KEY projects_criticality_index (criticality),
						KEY projects_status_index (status),
						CONSTRAINT projects_owner_id_foreign FOREIGN KEY (owner_id) REFERENCES users (id) ON DELETE SET NULL
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS project_user (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						project_id BIGINT UNSIGNED NOT NULL,
						user_id BIGINT UNSIGNED NOT NULL,
						access_level VARCHAR(30) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'analyst',
						assigned_by BIGINT UNSIGNED DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						UNIQUE KEY project_user_project_id_user_id_unique (project_id, user_id),
						KEY project_user_user_id_foreign (user_id),
						KEY project_user_assigned_by_foreign (assigned_by),
						CONSTRAINT project_user_assigned_by_foreign FOREIGN KEY (assigned_by) REFERENCES users (id) ON DELETE SET NULL,
						CONSTRAINT project_user_project_id_foreign FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
						CONSTRAINT project_user_user_id_foreign FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS repositories (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						project_id BIGINT UNSIGNED NOT NULL,
						provider VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						name VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						url VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						default_branch VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'main',
						verification_status VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending',
						verified_at TIMESTAMP NULL DEFAULT NULL,
						verified_by BIGINT UNSIGNED DEFAULT NULL,
						metadata JSON DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						KEY repositories_project_id_foreign (project_id),
						KEY repositories_verified_by_foreign (verified_by),
						KEY repositories_verification_status_index (verification_status),
						CONSTRAINT repositories_project_id_foreign FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
						CONSTRAINT repositories_verified_by_foreign FOREIGN KEY (verified_by) REFERENCES users (id) ON DELETE SET NULL
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS targets (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						project_id BIGINT UNSIGNED NOT NULL,
						type VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						name VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						base_url VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						hostname VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						verification_status VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending',
						verified_at TIMESTAMP NULL DEFAULT NULL,
						verified_by BIGINT UNSIGNED DEFAULT NULL,
						metadata JSON DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						KEY targets_project_id_foreign (project_id),
						KEY targets_verified_by_foreign (verified_by),
						KEY targets_type_index (type),
						KEY targets_hostname_index (hostname),
						KEY targets_verification_status_index (verification_status),
						CONSTRAINT targets_project_id_foreign FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
						CONSTRAINT targets_verified_by_foreign FOREIGN KEY (verified_by) REFERENCES users (id) ON DELETE SET NULL
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS scopes (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						project_id BIGINT UNSIGNED NOT NULL,
						target_id BIGINT UNSIGNED DEFAULT NULL,
						type VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						pattern VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						effect VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'allow',
						status VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'active',
						reason TEXT COLLATE utf8mb4_unicode_ci,
						created_by BIGINT UNSIGNED NOT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						KEY scopes_project_id_foreign (project_id),
						KEY scopes_target_id_foreign (target_id),
						KEY scopes_created_by_foreign (created_by),
						KEY scopes_type_index (type),
						KEY scopes_effect_index (effect),
						KEY scopes_status_index (status),
						CONSTRAINT scopes_created_by_foreign FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE CASCADE,
						CONSTRAINT scopes_project_id_foreign FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
						CONSTRAINT scopes_target_id_foreign FOREIGN KEY (target_id) REFERENCES targets (id) ON DELETE CASCADE
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS scan_profiles (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						`+"`key`"+` VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						name VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						description TEXT COLLATE utf8mb4_unicode_ci,
						allowed_target_types JSON NOT NULL,
						engine_keys JSON NOT NULL,
						policy JSON NOT NULL,
						active_testing TINYINT(1) NOT NULL DEFAULT '0',
						is_active TINYINT(1) NOT NULL DEFAULT '1',
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						UNIQUE KEY scan_profiles_key_unique (`+"`key`"+`),
						KEY scan_profiles_is_active_index (is_active)
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS security_engines (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						code VARCHAR(50) COLLATE utf8mb4_unicode_ci NOT NULL,
						name VARCHAR(100) COLLATE utf8mb4_unicode_ci NOT NULL,
						domain VARCHAR(50) COLLATE utf8mb4_unicode_ci NOT NULL,
						category VARCHAR(50) COLLATE utf8mb4_unicode_ci NOT NULL,
						version VARCHAR(50) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '1.0.0',
						adapter_version VARCHAR(50) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '1.0.0',
						container_image VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						resource_class VARCHAR(20) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'MEDIUM',
						enabled TINYINT(1) NOT NULL DEFAULT '1',
						status VARCHAR(30) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'AVAILABLE',
						supported_targets JSON DEFAULT NULL,
						default_timeout INT NOT NULL DEFAULT '300',
						cpu_limit DECIMAL(4,2) NOT NULL DEFAULT '1.50',
						memory_limit_mb INT NOT NULL DEFAULT '2048',
						description TEXT COLLATE utf8mb4_unicode_ci,
						last_health_check TIMESTAMP NULL DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						UNIQUE KEY security_engines_code_unique (code)
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS scan_profile_engines (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						profile_code VARCHAR(50) COLLATE utf8mb4_unicode_ci NOT NULL,
						security_engine_id BIGINT UNSIGNED NOT NULL,
						is_required TINYINT(1) NOT NULL DEFAULT '1',
						execution_order INT NOT NULL DEFAULT '1',
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						UNIQUE KEY scan_profile_engines_profile_code_security_engine_id_unique (profile_code, security_engine_id),
						KEY scan_profile_engines_security_engine_id_foreign (security_engine_id),
						CONSTRAINT scan_profile_engines_security_engine_id_foreign FOREIGN KEY (security_engine_id) REFERENCES security_engines (id) ON DELETE CASCADE
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS authorizations (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						code VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						project_id BIGINT UNSIGNED NOT NULL,
						repository_id BIGINT UNSIGNED DEFAULT NULL,
						target_id BIGINT UNSIGNED DEFAULT NULL,
						scan_profile_id BIGINT UNSIGNED NOT NULL,
						requested_by BIGINT UNSIGNED NOT NULL,
						approved_by BIGINT UNSIGNED DEFAULT NULL,
						status VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'active',
						valid_from DATETIME NOT NULL,
						valid_until DATETIME DEFAULT NULL,
						max_concurrency INT UNSIGNED NOT NULL DEFAULT '1',
						rate_limit_per_minute INT UNSIGNED NOT NULL DEFAULT '60',
						allowed_engines JSON NOT NULL,
						allowed_scope_snapshot JSON NOT NULL,
						denied_scope_snapshot JSON DEFAULT NULL,
						policy_snapshot JSON NOT NULL,
						notes TEXT COLLATE utf8mb4_unicode_ci,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						UNIQUE KEY authorizations_code_unique (code),
						KEY authorizations_project_id_foreign (project_id),
						KEY authorizations_repository_id_foreign (repository_id),
						KEY authorizations_target_id_foreign (target_id),
						KEY authorizations_scan_profile_id_foreign (scan_profile_id),
						KEY authorizations_requested_by_foreign (requested_by),
						KEY authorizations_approved_by_foreign (approved_by),
						KEY authorizations_status_index (status),
						CONSTRAINT authorizations_approved_by_foreign FOREIGN KEY (approved_by) REFERENCES users (id) ON DELETE CASCADE,
						CONSTRAINT authorizations_project_id_foreign FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
						CONSTRAINT authorizations_repository_id_foreign FOREIGN KEY (repository_id) REFERENCES repositories (id) ON DELETE SET NULL,
						CONSTRAINT authorizations_requested_by_foreign FOREIGN KEY (requested_by) REFERENCES users (id) ON DELETE CASCADE,
						CONSTRAINT authorizations_scan_profile_id_foreign FOREIGN KEY (scan_profile_id) REFERENCES scan_profiles (id) ON DELETE RESTRICT,
						CONSTRAINT authorizations_target_id_foreign FOREIGN KEY (target_id) REFERENCES targets (id) ON DELETE SET NULL
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
				)
			},
		},
		{
			Version: "0003",
			Name:    "create_scan_finding_and_audit_tables",
			Up: func(db *gorm.DB) error {
				return execDDLs(db,
					`CREATE TABLE IF NOT EXISTS workers (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						name VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						hostname VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						status VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'offline',
						capabilities JSON DEFAULT NULL,
						resource_limits JSON DEFAULT NULL,
						last_seen_at TIMESTAMP NULL DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						UNIQUE KEY workers_name_unique (name),
						KEY workers_status_index (status)
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS scan_jobs (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						code VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						project_id BIGINT UNSIGNED NOT NULL,
						repository_id BIGINT UNSIGNED DEFAULT NULL,
						target_id BIGINT UNSIGNED DEFAULT NULL,
						scan_profile_id BIGINT UNSIGNED NOT NULL,
						authorization_id BIGINT UNSIGNED NOT NULL,
						created_by BIGINT UNSIGNED NOT NULL,
						status VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'queued',
						progress TINYINT UNSIGNED NOT NULL DEFAULT '0',
						required_engine_count INT NOT NULL DEFAULT '0',
						completed_engine_count INT NOT NULL DEFAULT '0',
						failed_engine_count INT NOT NULL DEFAULT '0',
						coverage_pass TINYINT(1) NOT NULL DEFAULT '1',
						attempt INT UNSIGNED NOT NULL DEFAULT '0',
						queued_at TIMESTAMP NULL DEFAULT NULL,
						started_at TIMESTAMP NULL DEFAULT NULL,
						finished_at TIMESTAMP NULL DEFAULT NULL,
						cancelled_at TIMESTAMP NULL DEFAULT NULL,
						failure_reason TEXT COLLATE utf8mb4_unicode_ci,
						engine_plan JSON NOT NULL,
						execution_policy_snapshot JSON DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						UNIQUE KEY scan_jobs_code_unique (code),
						KEY scan_jobs_project_id_foreign (project_id),
						KEY scan_jobs_repository_id_foreign (repository_id),
						KEY scan_jobs_target_id_foreign (target_id),
						KEY scan_jobs_scan_profile_id_foreign (scan_profile_id),
						KEY scan_jobs_authorization_id_foreign (authorization_id),
						KEY scan_jobs_created_by_foreign (created_by),
						KEY scan_jobs_status_index (status),
						CONSTRAINT scan_jobs_authorization_id_foreign FOREIGN KEY (authorization_id) REFERENCES authorizations (id) ON DELETE RESTRICT,
						CONSTRAINT scan_jobs_created_by_foreign FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE CASCADE,
						CONSTRAINT scan_jobs_project_id_foreign FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
						CONSTRAINT scan_jobs_repository_id_foreign FOREIGN KEY (repository_id) REFERENCES repositories (id) ON DELETE SET NULL,
						CONSTRAINT scan_jobs_scan_profile_id_foreign FOREIGN KEY (scan_profile_id) REFERENCES scan_profiles (id) ON DELETE RESTRICT,
						CONSTRAINT scan_jobs_target_id_foreign FOREIGN KEY (target_id) REFERENCES targets (id) ON DELETE SET NULL
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS scan_runs (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						scan_job_id BIGINT UNSIGNED NOT NULL,
						worker_id BIGINT UNSIGNED DEFAULT NULL,
						engine_key VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						status VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'queued',
						exit_code INT UNSIGNED DEFAULT NULL,
						started_at TIMESTAMP NULL DEFAULT NULL,
						finished_at TIMESTAMP NULL DEFAULT NULL,
						failure_reason TEXT COLLATE utf8mb4_unicode_ci,
						command_spec JSON DEFAULT NULL,
						runtime_metrics JSON DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						KEY scan_runs_scan_job_id_foreign (scan_job_id),
						KEY scan_runs_worker_id_foreign (worker_id),
						KEY scan_runs_engine_key_index (engine_key),
						KEY scan_runs_status_index (status),
						CONSTRAINT scan_runs_scan_job_id_foreign FOREIGN KEY (scan_job_id) REFERENCES scan_jobs (id) ON DELETE CASCADE,
						CONSTRAINT scan_runs_worker_id_foreign FOREIGN KEY (worker_id) REFERENCES workers (id) ON DELETE SET NULL
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS findings (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						code VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						project_id BIGINT UNSIGNED NOT NULL,
						scan_job_id BIGINT UNSIGNED NOT NULL,
						scan_run_id BIGINT UNSIGNED DEFAULT NULL,
						engine_key VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						rule_id VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						title TEXT COLLATE utf8mb4_unicode_ci NOT NULL,
						severity_raw VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						severity VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'informational',
						confidence DECIMAL(3,2) DEFAULT NULL,
						asset_type VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						asset_identifier VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						file_path TEXT COLLATE utf8mb4_unicode_ci,
						line_start INT UNSIGNED DEFAULT NULL,
						line_end INT UNSIGNED DEFAULT NULL,
						http_method VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						endpoint TEXT COLLATE utf8mb4_unicode_ci,
						cwe VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						owasp VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						cve VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						cvss DECIMAL(3,1) DEFAULT NULL,
						status VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'open',
						dedup_key VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						evidence_summary JSON DEFAULT NULL,
						normalization_metadata JSON DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						verification_status VARCHAR(50) COLLATE utf8mb4_unicode_ci DEFAULT 'confirmed',
						verifier_rationale TEXT COLLATE utf8mb4_unicode_ci,
						dual_agent_consensus TINYINT(1) NOT NULL DEFAULT '0',
						PRIMARY KEY (id),
						UNIQUE KEY findings_scan_job_id_dedup_key_unique (scan_job_id, dedup_key),
						UNIQUE KEY findings_code_unique (code),
						KEY findings_project_id_foreign (project_id),
						KEY findings_scan_run_id_foreign (scan_run_id),
						KEY findings_engine_key_index (engine_key),
						KEY findings_rule_id_index (rule_id),
						KEY findings_severity_index (severity),
						KEY findings_asset_type_index (asset_type),
						KEY findings_cwe_index (cwe),
						KEY findings_owasp_index (owasp),
						KEY findings_cve_index (cve),
						KEY findings_status_index (status),
						KEY findings_dedup_key_index (dedup_key),
						CONSTRAINT findings_project_id_foreign FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE,
						CONSTRAINT findings_scan_job_id_foreign FOREIGN KEY (scan_job_id) REFERENCES scan_jobs (id) ON DELETE CASCADE,
						CONSTRAINT findings_scan_run_id_foreign FOREIGN KEY (scan_run_id) REFERENCES scan_runs (id) ON DELETE SET NULL
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS finding_evidences (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						finding_id BIGINT UNSIGNED NOT NULL,
						engine_key VARCHAR(50) COLLATE utf8mb4_unicode_ci NOT NULL,
						engine_version VARCHAR(50) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						confidence DECIMAL(3,2) NOT NULL DEFAULT '0.80',
						fingerprint_hash VARCHAR(64) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						evidence_summary JSON DEFAULT NULL,
						raw_artifact_path VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						KEY finding_evidences_finding_id_foreign (finding_id),
						KEY finding_evidences_fingerprint_hash_index (fingerprint_hash),
						CONSTRAINT finding_evidences_finding_id_foreign FOREIGN KEY (finding_id) REFERENCES findings (id) ON DELETE CASCADE
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS reports (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						scan_job_id BIGINT UNSIGNED NOT NULL,
						type VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'standard',
						status VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending',
						format VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pdf',
						artifact_path VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						generated_by BIGINT UNSIGNED DEFAULT NULL,
						generated_at TIMESTAMP NULL DEFAULT NULL,
						metadata JSON DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						KEY reports_scan_job_id_foreign (scan_job_id),
						KEY reports_generated_by_foreign (generated_by),
						KEY reports_status_index (status),
						CONSTRAINT reports_generated_by_foreign FOREIGN KEY (generated_by) REFERENCES users (id) ON DELETE SET NULL,
						CONSTRAINT reports_scan_job_id_foreign FOREIGN KEY (scan_job_id) REFERENCES scan_jobs (id) ON DELETE CASCADE
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS ai_analyses (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						finding_id BIGINT UNSIGNED DEFAULT NULL,
						scan_job_id BIGINT UNSIGNED DEFAULT NULL,
						model VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						status VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending',
						input_context JSON DEFAULT NULL,
						output JSON DEFAULT NULL,
						confidence DECIMAL(3,2) DEFAULT NULL,
						needs_human_review TINYINT(1) NOT NULL DEFAULT '1',
						failure_reason TEXT COLLATE utf8mb4_unicode_ci,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						KEY ai_analyses_finding_id_foreign (finding_id),
						KEY ai_analyses_scan_job_id_foreign (scan_job_id),
						KEY ai_analyses_status_index (status),
						CONSTRAINT ai_analyses_finding_id_foreign FOREIGN KEY (finding_id) REFERENCES findings (id) ON DELETE CASCADE,
						CONSTRAINT ai_analyses_scan_job_id_foreign FOREIGN KEY (scan_job_id) REFERENCES scan_jobs (id) ON DELETE CASCADE
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS artifacts (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						scan_job_id BIGINT UNSIGNED DEFAULT NULL,
						scan_run_id BIGINT UNSIGNED DEFAULT NULL,
						finding_id BIGINT UNSIGNED DEFAULT NULL,
						type VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						storage_disk VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'minio',
						path VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						sha256 VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						size_bytes BIGINT UNSIGNED DEFAULT NULL,
						metadata JSON DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						KEY artifacts_scan_job_id_foreign (scan_job_id),
						KEY artifacts_scan_run_id_foreign (scan_run_id),
						KEY artifacts_finding_id_foreign (finding_id),
						CONSTRAINT artifacts_finding_id_foreign FOREIGN KEY (finding_id) REFERENCES findings (id) ON DELETE CASCADE,
						CONSTRAINT artifacts_scan_job_id_foreign FOREIGN KEY (scan_job_id) REFERENCES scan_jobs (id) ON DELETE CASCADE,
						CONSTRAINT artifacts_scan_run_id_foreign FOREIGN KEY (scan_run_id) REFERENCES scan_runs (id) ON DELETE CASCADE
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS audit_logs (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						user_id BIGINT UNSIGNED DEFAULT NULL,
						project_id BIGINT UNSIGNED DEFAULT NULL,
						authorization_id BIGINT UNSIGNED DEFAULT NULL,
						scan_job_id BIGINT UNSIGNED DEFAULT NULL,
						action VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						result VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						actor_ip VARCHAR(45) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						target_type VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						target_id VARCHAR(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
						metadata JSON DEFAULT NULL,
						created_at TIMESTAMP NULL DEFAULT NULL,
						updated_at TIMESTAMP NULL DEFAULT NULL,
						PRIMARY KEY (id),
						KEY audit_logs_user_id_foreign (user_id),
						KEY audit_logs_project_id_foreign (project_id),
						KEY audit_logs_authorization_id_foreign (authorization_id),
						KEY audit_logs_scan_job_id_foreign (scan_job_id),
						KEY audit_logs_action_index (action),
						KEY audit_logs_result_index (result),
						CONSTRAINT audit_logs_authorization_id_foreign FOREIGN KEY (authorization_id) REFERENCES authorizations (id) ON DELETE SET NULL,
						CONSTRAINT audit_logs_project_id_foreign FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE SET NULL,
						CONSTRAINT audit_logs_scan_job_id_foreign FOREIGN KEY (scan_job_id) REFERENCES scan_jobs (id) ON DELETE SET NULL,
						CONSTRAINT audit_logs_user_id_foreign FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE SET NULL
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS jobs (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						queue VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						payload LONGTEXT COLLATE utf8mb4_unicode_ci NOT NULL,
						attempts TINYINT UNSIGNED NOT NULL,
						reserved_at INT UNSIGNED DEFAULT NULL,
						available_at INT UNSIGNED NOT NULL,
						created_at INT UNSIGNED NOT NULL,
						PRIMARY KEY (id),
						KEY jobs_queue_index (queue)
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS failed_jobs (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						uuid VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
						connection TEXT COLLATE utf8mb4_unicode_ci NOT NULL,
						queue TEXT COLLATE utf8mb4_unicode_ci NOT NULL,
						payload LONGTEXT COLLATE utf8mb4_unicode_ci NOT NULL,
						exception LONGTEXT COLLATE utf8mb4_unicode_ci NOT NULL,
						failed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
						PRIMARY KEY (id),
						UNIQUE KEY failed_jobs_uuid_unique (uuid)
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
				)
			},
		},
		{
			Version: "0004",
			Name:    "ensure_dual_agent_finding_columns",
			Up: func(db *gorm.DB) error {
				cols := []struct {
					name string
					ddl  string
				}{
					{"verification_status", "ALTER TABLE findings ADD COLUMN verification_status VARCHAR(50) NULL DEFAULT 'confirmed'"},
					{"verifier_rationale", "ALTER TABLE findings ADD COLUMN verifier_rationale TEXT NULL"},
					{"dual_agent_consensus", "ALTER TABLE findings ADD COLUMN dual_agent_consensus TINYINT(1) NOT NULL DEFAULT 0"},
				}
				for _, c := range cols {
					if !db.Migrator().HasColumn("findings", c.name) {
						if err := db.Exec(c.ddl).Error; err != nil {
							return fmt.Errorf("add findings.%s: %w", c.name, err)
						}
					}
				}
				return nil
			},
		},
		{
			Version: "0005",
			Name:    "create_neurolink_tables",
			Up: func(db *gorm.DB) error {
				return execDDLs(db,
					`CREATE TABLE IF NOT EXISTS neurolink_synapses (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						synapse_code VARCHAR(50) NOT NULL,
						pattern_key VARCHAR(120) NOT NULL,
						rule_id VARCHAR(255) NULL,
						cwe VARCHAR(100) NULL,
						category VARCHAR(150) NOT NULL,
						language VARCHAR(50) NOT NULL DEFAULT 'universal',
						learned_context TEXT NOT NULL,
						vulnerable_pattern TEXT NULL,
						remediation_patch TEXT NULL,
						resolution_notes TEXT NULL,
						feedback_score INT NOT NULL DEFAULT 1,
						accuracy_weight DECIMAL(5,2) NOT NULL DEFAULT 1.00,
						usage_count INT NOT NULL DEFAULT 1,
						is_verified TINYINT(1) NOT NULL DEFAULT 0,
						created_by BIGINT UNSIGNED NOT NULL DEFAULT 1,
						source_finding_id BIGINT UNSIGNED NULL,
						project_id BIGINT UNSIGNED NULL,
						created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
						updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
						PRIMARY KEY (id),
						UNIQUE KEY idx_neurolink_synapses_code (synapse_code),
						KEY idx_neurolink_synapses_pattern (pattern_key),
						KEY idx_neurolink_synapses_cwe (cwe)
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
					`CREATE TABLE IF NOT EXISTS neurolink_feedbacks (
						id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
						finding_id BIGINT UNSIGNED NOT NULL,
						user_id BIGINT UNSIGNED NOT NULL,
						rating VARCHAR(50) NOT NULL,
						user_notes TEXT NULL,
						custom_patch TEXT NULL,
						applied TINYINT(1) NOT NULL DEFAULT 1,
						created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
						updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
						PRIMARY KEY (id),
						KEY idx_neurolink_feedbacks_finding (finding_id),
						KEY idx_neurolink_feedbacks_user (user_id)
					) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
				)
			},
		},
	}
}

func execDDLs(db *gorm.DB, ddls ...string) error {
	for _, ddl := range ddls {
		if err := db.Exec(ddl).Error; err != nil {
			return err
		}
	}
	return nil
}

// RunMigrations applies all pending database migrations in order and records them in schema_migrations.
func RunMigrations(db *gorm.DB) (int, error) {
	if db == nil {
		return 0, fmt.Errorf("database handle is nil")
	}
	if err := db.Exec(createSchemaMigrationsSQL).Error; err != nil {
		return 0, fmt.Errorf("create schema_migrations table: %w", err)
	}

	var applied []struct {
		Version string
	}
	if err := db.Table("schema_migrations").Select("version").Scan(&applied).Error; err != nil {
		return 0, fmt.Errorf("read applied migrations: %w", err)
	}
	appliedSet := make(map[string]bool, len(applied))
	for _, row := range applied {
		appliedSet[row.Version] = true
	}

	count := 0
	for _, m := range RegisteredMigrations() {
		if appliedSet[m.Version] {
			continue
		}
		if err := m.Up(db); err != nil {
			return count, fmt.Errorf("migration %s (%s) failed: %w", m.Version, m.Name, err)
		}
		if err := db.Exec(
			"INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)",
			m.Version, m.Name, time.Now(),
		).Error; err != nil {
			return count, fmt.Errorf("record migration %s: %w", m.Version, err)
		}
		log.Printf("[MIGRATE] Applied %s_%s", m.Version, m.Name)
		count++
	}
	return count, nil
}

// GetMigrationStatuses inspects schema_migrations and returns the status of all registered migrations.
func GetMigrationStatuses(db *gorm.DB) ([]MigrationStatus, error) {
	if db == nil {
		return nil, fmt.Errorf("database handle is nil")
	}
	appliedAtByVersion := make(map[string]time.Time)
	if db.Migrator().HasTable("schema_migrations") {
		var rows []struct {
			Version   string    `gorm:"column:version"`
			AppliedAt time.Time `gorm:"column:applied_at"`
		}
		if err := db.Table("schema_migrations").Select("version, applied_at").Scan(&rows).Error; err != nil {
			return nil, err
		}
		for _, r := range rows {
			appliedAtByVersion[r.Version] = r.AppliedAt
		}
	}

	migs := RegisteredMigrations()
	out := make([]MigrationStatus, 0, len(migs))
	for _, m := range migs {
		st := MigrationStatus{
			Version: m.Version,
			Name:    m.Name,
		}
		if ts, ok := appliedAtByVersion[m.Version]; ok {
			tCopy := ts
			st.Applied = true
			st.AppliedAt = &tCopy
		}
		out = append(out, st)
	}
	return out, nil
}
