package seeders

import (
	"context"

	laravel "go.laravel.com"
)

var All = []laravel.Seeder{
	{
		Name: "database",
		Run:  database,
	},
	{
		Name: "categories",
		Run:  categories,
	},
	{
		Name: "articles",
		Run:  articles,
	},
}

func database(ctx context.Context) error {
	// _, err := factories.User.CreateMany(ctx, 10)

	// _, err := factories.User.Create(ctx, func(user *models.User) {
	// 	user.Name = "Test User"
	// 	user.Email = "test@example.com"
	// })

	// _, err := factories.Category.Create()

	// return err
	return nil
}
