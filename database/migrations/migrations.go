package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_create_roles_and_pages_tables", Run: createRolesAndPagesTables},
	{Name: "0001_01_01_000004_create_activity_log_table", Run: createActivityLogTable},
	{Name: "2026_12_03_051508_create_messages_table", Run: createMessagesTable},
	{Name: "2026_12_08_000000_add_is_admin_to_roles_table", Run: addIsAdminToRolesTable},
	{Name: "2026_12_08_000001_add_role_id_to_users_table", Run: addRoleIDToUsersTable},
	{Name: "2026_12_08_000002_drop_role_user_table", Run: dropRoleUserTable},
}
