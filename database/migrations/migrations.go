package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_29_092652_create_base_entity_schema", Run: createBaseEntitySchema},
	{Name: "2026_12_29_092828_create_web_schema", Run: createWebSchema},

	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},

	{Name: "2026_12_09_080626_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_29_100732_create_profiles_table", Run: createProfilesTable},
	{Name: "2026_12_29_100911_create_user_identities_table", Run: createUserIdentitiesTable},
	{Name: "2026_12_30_103947_create_articles_table", Run: createArticlesTable},
	{Name: "2026_12_30_110059_create_article_categories_table", Run: createArticleCategoriesTable},
}
