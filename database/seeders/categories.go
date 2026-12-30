package seeders

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"
)

type categorySeed struct {
	Title       string
	Slug        string
	Description string
	ParentSlug  string
}

var categorySeeds = []categorySeed{
	{
		Title:       "مهندسی نرم‌افزار",
		Slug:        "software-engineering",
		Description: "مفاهیم، روش‌ها و اصول مهندسی نرم‌افزار و توسعه سیستم‌های قابل نگهداری.",
	},
	{
		Title:       "برنامه‌نویسی",
		Slug:        "programming",
		Description: "زبان‌های برنامه‌نویسی، ابزارها و تکنیک‌های توسعه نرم‌افزار.",
	},
	{
		Title:       "معماری نرم‌افزار",
		Slug:        "software-architecture",
		Description: "طراحی معماری سیستم‌ها، الگوهای طراحی و تصمیم‌های فنی.",
		ParentSlug:  "software-engineering",
	},
	{
		Title:       "Backend Development",
		Slug:        "backend-development",
		Description: "توسعه سرویس‌های سمت سرور، APIها و سیستم‌های توزیع‌شده.",
		ParentSlug:  "software-engineering",
	},
	{
		Title:       "Frontend Development",
		Slug:        "frontend-development",
		Description: "توسعه رابط کاربری وب و تجربه کاربری مدرن.",
		ParentSlug:  "software-engineering",
	},
	{
		Title:       "پایگاه داده",
		Slug:        "databases",
		Description: "طراحی، بهینه‌سازی و مدیریت پایگاه‌های داده.",
		ParentSlug:  "software-engineering",
	},
	{
		Title:       "DevOps و زیرساخت",
		Slug:        "devops",
		Description: "زیرساخت، اتوماسیون، استقرار و مانیتورینگ نرم‌افزار.",
		ParentSlug:  "software-engineering",
	},
	{
		Title:       "Golang",
		Slug:        "golang",
		Description: "آموزش و بررسی زبان Go، ابزارها و اکوسیستم آن.",
		ParentSlug:  "programming",
	},
	{
		Title:       "TypeScript",
		Slug:        "typescript",
		Description: "برنامه‌نویسی TypeScript و توسعه نرم‌افزارهای مقیاس‌پذیر.",
		ParentSlug:  "programming",
	},
	{
		Title:       "امنیت نرم‌افزار",
		Slug:        "software-security",
		Description: "امنیت API، احراز هویت، کنترل دسترسی و محافظت از داده‌ها.",
		ParentSlug:  "software-engineering",
	},
	{
		Title:       "آموزش و راهنما",
		Slug:        "tutorials",
		Description: "راهنماهای عملی و آموزش‌های گام‌به‌گام توسعه نرم‌افزار.",
	},
	{
		Title:       "مسیر شغلی و توسعه فردی",
		Slug:        "career",
		Description: "مهارت‌های مهندسی، مسیر شغلی و رشد حرفه‌ای توسعه‌دهندگان.",
	},
}

func categories(ctx context.Context) error {
	categoryIDs := make(map[string]uuid.UUID, len(categorySeeds))

	for _, item := range categorySeeds {
		id, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("generate category UUID: %w", err)
		}

		now := time.Now().UTC()

		var parentID any

		if item.ParentSlug != "" {
			parent, ok := categoryIDs[item.ParentSlug]
			if !ok {
				return fmt.Errorf(
					"parent category %q not found for %q",
					item.ParentSlug,
					item.Slug,
				)
			}

			parentID = parent
		}

		_, err = db.Table("web.categories").InsertOrIgnore(
			ctx,
			db.Values{
				"id":          id,
				"parent_id":   parentID,
				"title":       item.Title,
				"slug":        item.Slug,
				"description": item.Description,
				"is_active":   true,
				"created_at":  now,
				"updated_at":  now,
			},
		)
		if err != nil {
			return fmt.Errorf("insert category %q: %w", item.Slug, err)
		}

		// Read the existing or newly inserted ID.
		categoryID, err := db.Table("web.categories").
			WhereEq("slug", item.Slug).
			Value[uuid.UUID](ctx, "id")

		if err != nil {
			return fmt.Errorf("find category %q: %w", item.Slug, err)
		}

		categoryIDs[item.Slug] = categoryID
	}

	return nil
}
