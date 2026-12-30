package seeders

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	laravel "go.laravel.com"
	"go.laravel.com/db"
)

type seedUser struct {
	ID uuid.UUID
}

type articleSeed struct {
	Title           string
	Slug            string
	Excerpt         string
	Content         string
	CoverImage      string
	Status          string
	DaysAgo         int
	ViewCount       int64
	MetaTitle       string
	MetaDescription string
	Categories      []string
}

var articleSeeds = []articleSeed{
	{
		Title:   "چرا Go انتخاب مناسبی برای توسعه بک‌اند است؟",
		Slug:    "why-golang-for-backend-development",
		Excerpt: "زبان Go با سادگی، کارایی و مدل هم‌زمانی قدرتمند خود به یکی از گزینه‌های محبوب برای ساخت سرویس‌های بک‌اند تبدیل شده است.",
		Content: `## مقدمه

انتخاب زبان برنامه‌نویسی برای توسعه بک‌اند، یکی از تصمیم‌های مهم در طراحی یک محصول نرم‌افزاری است. این انتخاب روی کارایی، هزینه نگهداری، سرعت توسعه و مقیاس‌پذیری سیستم تأثیر مستقیم دارد.

Go با هدف ساخت نرم‌افزارهای ساده، سریع و قابل نگهداری طراحی شده است. این زبان تلاش می‌کند پیچیدگی‌های غیرضروری را کاهش دهد و در عین حال ابزارهای مناسبی برای ساخت سرویس‌های شبکه‌ای در اختیار توسعه‌دهنده قرار دهد.

## مدل هم‌زمانی

یکی از نقاط قوت Go، Goroutine و Channel است. Goroutineها امکان اجرای هم‌زمان وظایف را با سربار نسبتاً کم فراهم می‌کنند. این ویژگی برای APIها، پردازش درخواست‌ها و سرویس‌های شبکه‌ای بسیار کاربردی است.

## سادگی در نگهداری

ساختار زبان، ابزارهای استاندارد و الگوهای رایج Go باعث می‌شوند تیم‌ها بتوانند کدهای قابل پیش‌بینی‌تری بنویسند. ابزارهایی مانند go test، go fmt و go vet نیز بخش مهمی از چرخه توسعه هستند.

## جمع‌بندی

Go برای ساخت API، سرویس‌های زیرساختی، ابزارهای CLI و سیستم‌های توزیع‌شده گزینه‌ای جدی است؛ البته انتخاب نهایی باید بر اساس نیاز پروژه و توانایی تیم انجام شود.`,
		CoverImage:      "/storage/articles/golang-backend.webp",
		Status:          "published",
		DaysAgo:         18,
		ViewCount:       2840,
		MetaTitle:       "چرا Go برای توسعه بک‌اند مناسب است؟",
		MetaDescription: "بررسی مزایای Go برای توسعه بک‌اند، هم‌زمانی، کارایی و نگهداری نرم‌افزار.",
		Categories:      []string{"golang", "backend-development", "programming"},
	},
	{
		Title:   "طراحی REST API حرفه‌ای با Go",
		Slug:    "building-professional-rest-apis-with-go",
		Excerpt: "در این راهنما با اصول طراحی APIهای قابل نگهداری، مدیریت خطا، اعتبارسنجی و ساختاردهی لایه‌های بک‌اند آشنا می‌شویم.",
		Content: `## طراحی API از قرارداد شروع می‌شود

یک API خوب تنها مجموعه‌ای از Endpointها نیست. قرارداد ورودی و خروجی، کدهای وضعیت HTTP، ساختار خطاها و رفتارهای قابل پیش‌بینی بخش مهمی از طراحی آن هستند.

## ساختار پاسخ استاندارد

بهتر است پاسخ‌های API در یک قالب ثابت ارائه شوند. برای مثال، پاسخ موفق می‌تواند شامل وضعیت، پیام و داده باشد. پاسخ خطا نیز باید کد مناسب HTTP و پیام قابل فهم داشته باشد.

## اعتبارسنجی ورودی

اعتبارسنجی باید در مرز ورود اطلاعات به سیستم انجام شود. داده نامعتبر نباید به لایه سرویس یا دیتابیس راه پیدا کند. علاوه بر بررسی نوع داده، محدودیت طول، قالب، مقدار مجاز و قواعد کسب‌وکار نیز اهمیت دارند.

## مدیریت خطا

خطاهای داخلی را از خطاهای قابل نمایش به کاربر جدا کنید. جزئیات حساس مانند Query دیتابیس یا Stack Trace نباید در پاسخ عمومی API منتشر شوند.

## نتیجه

طراحی API حرفه‌ای یعنی قرارداد روشن، رفتار یکسان، خطای قابل پیش‌بینی و ساختاری که با رشد پروژه قابل توسعه باقی بماند.`,
		CoverImage:      "/storage/articles/go-rest-api.webp",
		Status:          "published",
		DaysAgo:         14,
		ViewCount:       1965,
		MetaTitle:       "آموزش طراحی REST API با Go",
		MetaDescription: "اصول ساخت REST API حرفه‌ای در Go با تمرکز بر ساختار، اعتبارسنجی و مدیریت خطا.",
		Categories:      []string{"golang", "backend-development", "tutorials"},
	},
	{
		Title:   "اصول طراحی دیتابیس PostgreSQL برای پروژه‌های واقعی",
		Slug:    "postgresql-database-design-principles",
		Excerpt: "طراحی صحیح Schema، انتخاب نوع داده و تعریف محدودیت‌ها می‌تواند از بسیاری از مشکلات آینده پروژه جلوگیری کند.",
		Content: `## دیتابیس بخشی از معماری سیستم است

طراحی دیتابیس نباید صرفاً بر اساس نیاز یک صفحه یا یک فرم انجام شود. مدل داده باید واقعیت‌های کسب‌وکار را نمایش دهد و در برابر تغییرات آینده انعطاف‌پذیر باشد.

## Schemaهای مستقل

در PostgreSQL می‌توان از Schema برای گروه‌بندی منطقی جداول استفاده کرد. برای مثال، اطلاعات پایه کاربران می‌توانند در یک Schema و اطلاعات محتوایی در Schema دیگری قرار بگیرند.

## کلیدها و محدودیت‌ها

Primary Key، Foreign Key، Unique و Check Constraint تنها ابزارهای دیتابیس نیستند؛ آن‌ها بخشی از تضمین صحت داده هستند. هر قانونی که امکان اعمال آن در دیتابیس وجود دارد، بهتر است فقط به منطق برنامه وابسته نباشد.

## ایندکس‌گذاری

ایندکس‌ها باید بر اساس Queryهای واقعی طراحی شوند. ایجاد ایندکس بیش از حد، هزینه نوشتن و نگهداری دیتابیس را افزایش می‌دهد.

## جمع‌بندی

یک طراحی خوب PostgreSQL ترکیبی از مدل‌سازی صحیح، محدودیت‌های مناسب، ایندکس‌های هدفمند و بررسی Query Plan است.`,
		CoverImage:      "/storage/articles/postgresql-design.webp",
		Status:          "published",
		DaysAgo:         11,
		ViewCount:       3421,
		MetaTitle:       "اصول حرفه‌ای طراحی دیتابیس PostgreSQL",
		MetaDescription: "راهنمای طراحی Schema، روابط، محدودیت‌ها و ایندکس‌ها در PostgreSQL.",
		Categories:      []string{"databases", "backend-development", "software-engineering"},
	},
	{
		Title:   "UUIDv7 چیست و چه تفاوتی با UUIDv4 دارد؟",
		Slug:    "uuidv7-vs-uuidv4",
		Excerpt: "UUIDv7 علاوه بر یکتایی، ترتیب زمانی تقریبی دارد و می‌تواند برای کلیدهای اصلی دیتابیس انتخاب مناسبی باشد.",
		Content: `## مشکل UUIDv4

UUIDv4 به شکل تصادفی تولید می‌شود. این ویژگی برای یکتایی مناسب است، اما ترتیب زمانی ندارد. درج شناسه‌های تصادفی در یک ایندکس B-tree ممکن است باعث پراکندگی صفحات و افزایش هزینه نگهداری ایندکس شود.

## UUIDv7 چگونه کار می‌کند؟

UUIDv7 از اطلاعات زمانی در بخش ابتدایی شناسه استفاده می‌کند و بخش باقی‌مانده آن برای یکتایی و تولید مقادیر متفاوت به کار می‌رود. در نتیجه شناسه‌ها معمولاً ترتیب زمانی تقریبی دارند.

## مزیت برای PostgreSQL

استفاده از UUIDv7 می‌تواند locality درج در ایندکس را بهتر کند. با این حال عملکرد واقعی به الگوی بار، اندازه جدول و طراحی ایندکس وابسته است و باید اندازه‌گیری شود.

## چه زمانی استفاده کنیم؟

اگر به شناسه‌های توزیع‌شده نیاز دارید و نمی‌خواهید از Sequence عددی استفاده کنید، UUIDv7 گزینه قابل بررسی است. توجه کنید که UUIDv7 اطلاعات زمانی تقریبی تولید شناسه را آشکار می‌کند.

## نتیجه

UUIDv7 جایگزین مناسبی برای UUIDv4 در بسیاری از سیستم‌های جدید است، اما انتخاب آن باید با در نظر گرفتن نیازهای امنیتی و عملیاتی انجام شود.`,
		CoverImage:      "/storage/articles/uuidv7.webp",
		Status:          "published",
		DaysAgo:         8,
		ViewCount:       4120,
		MetaTitle:       "UUIDv7 در برابر UUIDv4؛ کدام بهتر است؟",
		MetaDescription: "بررسی ساختار UUIDv7، ترتیب زمانی و مزایای آن برای کلید اصلی PostgreSQL.",
		Categories:      []string{"databases", "software-engineering"},
	},
	{
		Title:   "معماری لایه‌ای در بک‌اند؛ Controller، Service و مدل داده",
		Slug:    "layered-architecture-in-backend",
		Excerpt: "تفکیک مسئولیت‌ها به ساخت کدهایی کمک می‌کند که تست‌پذیرتر، خواناتر و قابل توسعه‌تر باشند.",
		Content: `## چرا تفکیک مسئولیت مهم است؟

وقتی تمام منطق HTTP، قواعد کسب‌وکار و عملیات دیتابیس در یک تابع قرار می‌گیرند، تغییر و تست سیستم دشوار می‌شود.

## مسئولیت Controller

Controller باید درخواست را دریافت کند، ورودی را اعتبارسنجی کند، عملیات موردنیاز را فراخوانی کند و پاسخ HTTP مناسب را برگرداند.

## مسئولیت Service

Service محل اجرای قواعد کسب‌وکار است. این لایه باید بتواند بدون وابستگی غیرضروری به جزئیات HTTP مورد استفاده قرار بگیرد.

## دسترسی به داده

لایه داده مسئول اجرای Queryها و تعامل با دیتابیس است. استفاده از Repository در همه پروژه‌ها الزامی نیست؛ گاهی Query Builder یا SQL مستقیم ساختار ساده‌تر و شفاف‌تری ارائه می‌دهد.

## تعادل در معماری

هدف، ساخت بیشترین تعداد لایه نیست. معماری مناسب باید پیچیدگی واقعی پروژه را مدیریت کند و از abstractionهای بدون نیاز جلوگیری کند.`,
		CoverImage:      "/storage/articles/layered-architecture.webp",
		Status:          "published",
		DaysAgo:         6,
		ViewCount:       1580,
		MetaTitle:       "معماری لایه‌ای در بک‌اند چیست؟",
		MetaDescription: "بررسی مسئولیت Controller، Service و لایه دسترسی به داده در معماری بک‌اند.",
		Categories:      []string{"software-architecture", "backend-development"},
	},
	{
		Title:   "مدیریت Secretها و متغیرهای محیطی در پروژه‌های Go",
		Slug:    "managing-secrets-in-go-applications",
		Excerpt: "اطلاعات حساس مانند کلیدهای امضا و رمزهای دیتابیس باید خارج از کد منبع مدیریت شوند.",
		Content: `## Secret چیست؟

کلیدهای API، رمز عبور دیتابیس، کلید امضای JWT و اطلاعات اتصال سرویس‌ها جزو داده‌های حساسی هستند که افشای آن‌ها می‌تواند امنیت کل سیستم را به خطر بیندازد.

## جداسازی محیط‌ها

محیط توسعه، تست و Production باید تنظیمات مستقل داشته باشند. فایل‌های محلی مانند .env نباید وارد مخزن Git شوند.

## مدیریت دسترسی

صرفاً خارج کردن Secret از کد کافی نیست. دسترسی به فایل‌ها، متغیرهای محیطی و سیستم مدیریت Secret باید محدود و قابل حسابرسی باشد.

## چرخش کلیدها

برای کلیدهای حساس باید برنامه مشخصی برای Rotation وجود داشته باشد. سیستم باید بتواند تغییر کلید را بدون ایجاد اختلال غیرضروری مدیریت کند.

## نتیجه

مدیریت Secret بخشی از طراحی امنیتی سیستم است و باید از ابتدای توسعه در نظر گرفته شود.`,
		CoverImage:      "/storage/articles/go-secrets.webp",
		Status:          "published",
		DaysAgo:         4,
		ViewCount:       920,
		MetaTitle:       "مدیریت امن Secretها در Go",
		MetaDescription: "روش‌های مدیریت کلیدها، رمزها و متغیرهای محیطی در پروژه‌های Go.",
		Categories:      []string{"golang", "software-security", "devops"},
	},
	{
		Title:   "بهینه‌سازی عملکرد API با تحلیل Queryهای PostgreSQL",
		Slug:    "optimize-api-performance-postgresql-queries",
		Excerpt: "بسیاری از مشکلات کندی API از Queryهای نامناسب، ایندکس‌های ناکافی یا دریافت داده بیش از نیاز ناشی می‌شوند.",
		Content: `## ابتدا اندازه‌گیری کنید

قبل از بهینه‌سازی باید مشخص شود زمان درخواست در کدام بخش مصرف می‌شود. ابزارهای Profiling و ثبت زمان Queryها به پیدا کردن گلوگاه کمک می‌کنند.

## استفاده از EXPLAIN ANALYZE

با EXPLAIN ANALYZE می‌توان برنامه اجرای Query و زمان واقعی بخش‌های مختلف آن را بررسی کرد. این ابزار کمک می‌کند تفاوت میان تخمین Planner و رفتار واقعی Query مشخص شود.

## جلوگیری از N+1

اگر برای هر رکورد یک Query جداگانه اجرا شود، تعداد رفت‌وآمدها به دیتابیس افزایش پیدا می‌کند. استفاده صحیح از Join یا Preload می‌تواند این مشکل را کاهش دهد.

## دریافت داده به اندازه نیاز

Pagination، انتخاب ستون‌های ضروری و محدود کردن نتایج، فشار روی دیتابیس و شبکه را کاهش می‌دهند.

## جمع‌بندی

بهینه‌سازی موفق با اندازه‌گیری شروع می‌شود و با بررسی مجدد نتیجه به پایان می‌رسد.`,
		CoverImage:      "/storage/articles/postgresql-performance.webp",
		Status:          "published",
		DaysAgo:         2,
		ViewCount:       765,
		MetaTitle:       "بهینه‌سازی Queryهای PostgreSQL برای API",
		MetaDescription: "راهنمای تحلیل Query، ایندکس‌گذاری و کاهش زمان پاسخ API با PostgreSQL.",
		Categories:      []string{"databases", "backend-development"},
	},
	{
		Title:   "آشنایی با OAuth 2.0 و معماری Single Sign-On",
		Slug:    "oauth2-and-single-sign-on-architecture",
		Excerpt: "SSO به کاربران اجازه می‌دهد با یک بار احراز هویت، به چند اپلیکیشن مستقل دسترسی پیدا کنند.",
		Content: `## مسئله احراز هویت چندسامانه‌ای

در سازمان‌هایی که چند اپلیکیشن مستقل دارند، مدیریت حساب‌های کاربری جداگانه تجربه کاربری نامناسبی ایجاد می‌کند و نگهداری امنیت را دشوارتر می‌سازد.

## نقش سرویس مرکزی

در معماری SSO، یک سرویس مرکزی مسئول احراز هویت کاربر است. اپلیکیشن‌ها به‌جای مدیریت مستقل ورود، از طریق پروتکل مشخص با سرویس مرکزی تعامل می‌کنند.

## Authorization Code Flow

در OAuth 2.0، اپلیکیشن کاربر را به Authorization Server هدایت می‌کند. پس از تأیید کاربر، یک Authorization Code به آدرس بازگشت اپلیکیشن ارسال می‌شود و اپلیکیشن آن را با Token مبادله می‌کند.

## استفاده از PKCE

PKCE با استفاده از Code Verifier و Code Challenge از سوءاستفاده از Authorization Code جلوگیری می‌کند و برای کلاینت‌های عمومی اهمیت ویژه‌ای دارد.

## اعتبارسنجی Token

اپلیکیشن می‌تواند با استفاده از Introspection وضعیت Token را از سرویس مرکزی بررسی کند. نتیجه باید با هویت و Client مورد انتظار اپلیکیشن تطبیق داده شود.`,
		CoverImage:      "/storage/articles/sso-oauth2.webp",
		Status:          "published",
		DaysAgo:         1,
		ViewCount:       530,
		MetaTitle:       "OAuth 2.0 و معماری SSO",
		MetaDescription: "آموزش مفاهیم OAuth 2.0، Authorization Code، PKCE و Single Sign-On.",
		Categories:      []string{"software-security", "software-architecture", "backend-development"},
	},
	{
		Title:   "مقایسه Radix UI و Base UI در توسعه رابط کاربری",
		Slug:    "radix-ui-vs-base-ui",
		Excerpt: "انتخاب کتابخانه کامپوننت‌های Headless بر کنترل‌پذیری، دسترس‌پذیری و تجربه توسعه تأثیر می‌گذارد.",
		Content: `## کتابخانه Headless چیست؟

کتابخانه‌های Headless رفتار و منطق کامپوننت را فراهم می‌کنند، اما ظاهر آن را به سیستم طراحی پروژه واگذار می‌کنند.

## Radix UI

Radix UI مجموعه‌ای از Primitiveهای قابل دسترس و قابل ترکیب ارائه می‌دهد. این کتابخانه در اکوسیستم React و پروژه‌های مبتنی بر shadcn/ui شناخته‌شده است.

## Base UI

Base UI نیز مجموعه‌ای از کامپوننت‌های بدون ظاهر از پیش تعیین‌شده ارائه می‌کند. این ابزار برای ساخت سیستم‌های طراحی سفارشی قابل بررسی است.

## معیارهای انتخاب

دسترس‌پذیری، API کامپوننت‌ها، پایداری، سازگاری با نسخه React و میزان پوشش نیازهای محصول باید در انتخاب لحاظ شوند.

## نتیجه

هیچ کتابخانه‌ای برای همه پروژه‌ها بهترین نیست. انتخاب باید بر اساس نیازهای واقعی محصول و هزینه نگهداری انجام شود.`,
		CoverImage:      "/storage/articles/radix-vs-base-ui.webp",
		Status:          "draft",
		ViewCount:       0,
		MetaTitle:       "Radix UI در برابر Base UI",
		MetaDescription: "مقایسه کتابخانه‌های Headless UI برای توسعه سیستم طراحی React.",
		Categories:      []string{"frontend-development", "typescript"},
	},
	{
		Title:   "چک‌لیست استقرار امن یک سرویس Go در لینوکس",
		Slug:    "secure-go-service-deployment-linux",
		Excerpt: "از ساخت فایل اجرایی تا تنظیم Systemd، دسترسی فایل‌ها، Reverse Proxy و مانیتورینگ؛ یک چک‌لیست عملی برای Production.",
		Content: `## ساخت قابل تکرار

فرآیند Build باید قابل تکرار باشد و نسخه Go، وابستگی‌ها و تنظیمات محیطی در آن مشخص باشند.

## اجرای سرویس با Systemd

سرویس باید با یک کاربر محدود اجرا شود. تنظیم Restart Policy، محدودیت دسترسی و مدیریت صحیح Signalها در پایداری سرویس اهمیت دارند.

## Reverse Proxy و TLS

قرار دادن Nginx یا یک Reverse Proxy مشابه در جلوی سرویس، مدیریت TLS، محدودیت درخواست و مسیرهای عمومی را ساده‌تر می‌کند.

## لاگ و مانیتورینگ

ثبت لاگ ساختاریافته، Health Check و اندازه‌گیری منابع سیستم برای تشخیص مشکلات Production ضروری است.

## نتیجه

استقرار حرفه‌ای تنها اجرای فایل باینری نیست؛ باید امنیت، مشاهده‌پذیری، بازیابی و نگهداری سرویس نیز در نظر گرفته شوند.`,
		CoverImage:      "/storage/articles/go-linux-deployment.webp",
		Status:          "archived",
		DaysAgo:         90,
		ViewCount:       6840,
		MetaTitle:       "استقرار امن Go در Linux و Systemd",
		MetaDescription: "چک‌لیست استقرار Production سرویس Go با Systemd، Nginx و مانیتورینگ.",
		Categories:      []string{"devops", "golang", "software-security"},
	},
}

func articles(ctx context.Context) error {
	// Ensure categories exist even when this seeder runs alone.
	if err := laravel.CallSeeder(ctx, "categories"); err != nil {
		return fmt.Errorf("seed categories: %w", err)
	}

	// Find an existing active user for article authorship.
	users, err := db.Table("base_entity.users").
		WhereEq("status", "active").
		OrderBy("created_at").
		Select("id").
		Limit(1).
		Get[seedUser](ctx)

	if err != nil {
		return fmt.Errorf("find article author: %w", err)
	}

	if len(users) == 0 {
		return fmt.Errorf(
			"no active user found; create an active user before seeding articles",
		)
	}

	authorID := users[0].ID
	now := time.Now().UTC()

	for _, item := range articleSeeds {
		articleID, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("generate article UUID: %w", err)
		}

		var publishedAt any

		if item.Status == "published" || item.Status == "archived" {
			date := now.AddDate(0, 0, -item.DaysAgo)
			publishedAt = date
		}

		meta := db.JSON[map[string]any]{
			V: map[string]any{
				"reading_time": estimateReadingTime(item.Content),
				"featured":     item.ViewCount >= 3000,
				"tags":         item.Categories,
				"source":       "seed",
			},
		}

		_, err = db.Table("web.articles").InsertOrIgnore(
			ctx,
			db.Values{
				"id":               articleID,
				"title":            item.Title,
				"slug":             item.Slug,
				"excerpt":          item.Excerpt,
				"content":          item.Content,
				"cover_image":      item.CoverImage,
				"status":           item.Status,
				"published_at":     publishedAt,
				"view_count":       item.ViewCount,
				"author_id":        authorID,
				"meta_title":       item.MetaTitle,
				"meta_description": item.MetaDescription,
				"meta":             meta,
				"created_at":       now,
				"updated_at":       now,
			},
		)

		if err != nil {
			return fmt.Errorf("insert article %q: %w", item.Slug, err)
		}

		// Get the existing or newly inserted article ID.
		savedArticleID, err := db.Table("web.articles").
			WhereEq("slug", item.Slug).
			Value[uuid.UUID](ctx, "id")

		if err != nil {
			return fmt.Errorf("find article %q: %w", item.Slug, err)
		}

		// Attach categories through the pivot table.
		for _, categorySlug := range item.Categories {
			categoryID, err := db.Table("web.categories").
				WhereEq("slug", categorySlug).
				Value[uuid.UUID](ctx, "id")

			if err != nil {
				return fmt.Errorf(
					"find category %q for article %q: %w",
					categorySlug,
					item.Slug,
					err,
				)
			}

			_, err = db.Table("web.article_categories").InsertOrIgnore(
				ctx,
				db.Values{
					"article_id":  savedArticleID,
					"category_id": categoryID,
				},
			)

			if err != nil {
				return fmt.Errorf(
					"attach category %q to article %q: %w",
					categorySlug,
					item.Slug,
					err,
				)
			}
		}
	}

	return nil
}

func estimateReadingTime(content string) int {
	words := len([]rune(content)) / 5

	minutes := words / 200
	if minutes < 1 {
		return 1
	}

	return minutes
}
