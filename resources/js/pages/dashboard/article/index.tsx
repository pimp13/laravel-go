import { useMemo, useState } from "react";
import {
  LayoutGrid,
  List,
  Search,
  Plus,
  Eye,
  FileText,
  MoreHorizontal,
  Pencil,
  Trash2,
  ArrowUpDown,
  CalendarDays,
} from "lucide-react";
import { MainLayout } from "@/components/layout/main-layout";
import { DashboardLayout } from "@/pages/dashboard/layout";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

import { mediaURL } from "@/lib/api";
import { ArticleCover } from "@/features/dashboard/article/components/article-cover-img";

type ArticleStatus = "published" | "draft" | "archived";

type Article = {
  id: string;
  title: string;
  slug: string;
  excerpt: string;
  cover_image: string | null;
  status: ArticleStatus;
  published_at: string | null;
  view_count: number;
  created_at: string;
  meta_title: string;
  meta_description: string;
  categories: {
    id: string;
    article_id: string;
    slug: string;
    title: string;
  }[];
};

type ArticlesPageProps = {
  articles: Article[];
  onCreate?: () => void;
  onEdit?: (article: Article) => void;
  onDelete?: (article: Article) => void;
};

type ViewMode = "table" | "grid";

const statusConfig = {
  published: {
    label: "منتشر شده",
    variant: "default" as const,
  },
  draft: {
    label: "پیش‌نویس",
    variant: "secondary" as const,
  },
  archived: {
    label: "بایگانی شده",
    variant: "outline" as const,
  },
};

const formatDate = (date: string | null) => {
  if (!date) return "—";

  return new Intl.DateTimeFormat("fa-IR", {
    year: "numeric",
    month: "short",
    day: "numeric",
  }).format(new Date(date));
};

const formatNumber = (value: number) =>
  new Intl.NumberFormat("fa-IR").format(value);

export default function ArticlesPage({ articles }: ArticlesPageProps) {
  // Hooks
  const [view, setView] = useState<ViewMode>("table");
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState("all");
  const [sort, setSort] = useState("newest");

  // Filter data
  const filteredArticles = useMemo(() => {
    const query = search.trim().toLowerCase();

    const result = articles.filter((article) => {
      const matchesSearch =
        !query ||
        article.title.toLowerCase().includes(query) ||
        article.slug.toLowerCase().includes(query) ||
        article.excerpt.toLowerCase().includes(query);

      const matchesStatus = status === "all" || article.status === status;

      return matchesSearch && matchesStatus;
    });

    return result.sort((a, b) => {
      if (sort === "newest") {
        return (
          new Date(b.created_at).getTime() - new Date(a.created_at).getTime()
        );
      }

      if (sort === "oldest") {
        return (
          new Date(a.created_at).getTime() - new Date(b.created_at).getTime()
        );
      }

      if (sort === "views") {
        return b.view_count - a.view_count;
      }

      return 0;
    });
  }, [articles, search, status, sort]);

  const publishedCount = articles.filter(
    (a) => a.status === "published",
  ).length;

  const draftCount = articles.filter((a) => a.status === "draft").length;

  const archivedCount = articles.filter((a) => a.status === "archived").length;

  // Actions
  const onCreate = async () => {
    console.log("onCreate called!");
  };
  const onEdit = async () => {
    console.log("onEdit called!");
  };
  const onDelete = async () => {
    console.log("onDelete called!");
  };

  return (
    <Card className="" dir="rtl">
      <CardHeader className="space-y-6">
        {/* Header */}
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h1 className="text-2xl font-bold tracking-tight">مدیریت مقالات</h1>
            <p className="mt-1 text-sm text-muted-foreground">
              مدیریت، ویرایش و انتشار مقالات وب‌سایت
            </p>
          </div>

          <Button onClick={onCreate}>
            <Plus className="ml-2 size-4" />
            مقاله جدید
          </Button>
        </div>

        {/* Statistics */}
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <StatCard
            title="تمام مقالات"
            value={articles.length}
            icon={<FileText className="size-5" />}
          />

          <StatCard
            title="منتشر شده"
            value={publishedCount}
            icon={<Eye className="size-5" />}
          />

          <StatCard
            title="پیش‌نویس"
            value={draftCount}
            icon={<Pencil className="size-5" />}
          />

          <StatCard
            title="بایگانی شده"
            value={archivedCount}
            icon={<CalendarDays className="size-5" />}
          />
        </div>

        {/* Filters */}
        <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div className="relative w-full lg:max-w-sm">
            <Search className="absolute right-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />

            <Input
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="جست‌وجوی عنوان، اسلاگ یا محتوا..."
              className="pr-9"
            />
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <Select
              value={status}
              onValueChange={(value) => {
                if (value !== null) {
                  setStatus(value);
                }
              }}
            >
              <SelectTrigger className="w-37.5">
                <SelectValue placeholder="وضعیت مقاله" />
              </SelectTrigger>

              <SelectContent>
                <SelectItem value="all">تمام وضعیت‌ها</SelectItem>
                <SelectItem value="published">منتشر شده</SelectItem>
                <SelectItem value="draft">پیش‌نویس</SelectItem>
                <SelectItem value="archived">بایگانی شده</SelectItem>
              </SelectContent>
            </Select>

            <Select
              value={sort}
              onValueChange={(value) => {
                if (value !== null) {
                  setSort(value);
                }
              }}
            >
              <SelectTrigger className="w-37.5">
                <ArrowUpDown className="ml-2 size-4" />
                <SelectValue placeholder="مرتب‌سازی" />
              </SelectTrigger>

              <SelectContent>
                <SelectItem value="newest">جدیدترین</SelectItem>
                <SelectItem value="oldest">قدیمی‌ترین</SelectItem>
                <SelectItem value="views">بیشترین بازدید</SelectItem>
              </SelectContent>
            </Select>

            {/* View Switcher */}
            <div className="flex items-center rounded-lg border p-1">
              <Button
                size="icon"
                variant={view === "table" ? "secondary" : "ghost"}
                onClick={() => setView("table")}
                aria-label="نمایش جدولی"
              >
                <List className="size-4" />
              </Button>

              <Button
                size="icon"
                variant={view === "grid" ? "secondary" : "ghost"}
                onClick={() => setView("grid")}
                aria-label="نمایش کارتی"
              >
                <LayoutGrid className="size-4" />
              </Button>
            </div>
          </div>
        </div>

        {/* Results */}
        <div className="text-sm text-muted-foreground">
          نمایش {formatNumber(filteredArticles.length)} مقاله
        </div>
      </CardHeader>

      <CardContent>
        {filteredArticles.length === 0 ? (
          <Card>
            <CardContent className="flex min-h-60 flex-col items-center justify-center gap-3">
              <FileText className="size-10 text-muted-foreground" />
              <p className="font-medium">مقاله‌ای پیدا نشد</p>
              <p className="text-sm text-muted-foreground">
                عبارت جست‌وجو یا فیلتر وضعیت را تغییر بده.
              </p>
            </CardContent>
          </Card>
        ) : view === "table" ? (
          /* Table View */
          <div className="overflow-hidden rounded-xl border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-87.5">مقاله</TableHead>
                  <TableHead>وضعیت</TableHead>
                  <TableHead>دسته‌بندی</TableHead>
                  <TableHead>بازدید</TableHead>
                  <TableHead>تاریخ انتشار</TableHead>
                  <TableHead className="text-left">عملیات</TableHead>
                </TableRow>
              </TableHeader>

              <TableBody>
                {filteredArticles.map((article) => (
                  <TableRow key={article.id}>
                    <TableCell>
                      <div className="flex items-center gap-3">
                        {/* <img
                        src={
                          article.cover_image
                            ? mediaURL(article.cover_image)
                            : "/placeholder.svg"
                        }
                        alt={article.title}
                        className="size-12 shrink-0 rounded-md object-cover"
                      /> */}
                        <ArticleCover
                          src={article.cover_image}
                          alt={article.title}
                          className="h-full w-16 rounded-lg object-cover"
                        />

                        <div className="min-w-0 space-y-1">
                          <p className="max-w-70 truncate font-medium">
                            {article.title}
                          </p>
                          <p className="max-w-70 truncate text-xs text-muted-foreground">
                            {article.slug}
                          </p>
                        </div>
                      </div>
                    </TableCell>

                    <TableCell>
                      <StatusBadge status={article.status} />
                    </TableCell>

                    <TableCell>
                      <div className="flex max-w-45 flex-wrap gap-1">
                        {article.categories?.slice(0, 2).map((category) => (
                          <Badge
                            key={category.id}
                            variant="outline"
                            className="text-xs"
                          >
                            {category.title}
                          </Badge>
                        ))}

                        {article.categories?.length > 2 && (
                          <Badge variant="secondary">
                            +{article.categories?.length - 2}
                          </Badge>
                        )}
                      </div>
                    </TableCell>

                    <TableCell>
                      <span className="flex items-center gap-1 text-sm">
                        <Eye className="size-3.5 text-muted-foreground" />
                        {formatNumber(article.view_count)}
                      </span>
                    </TableCell>

                    <TableCell className="whitespace-nowrap text-sm text-muted-foreground">
                      {formatDate(article.published_at)}
                    </TableCell>

                    <TableCell>
                      <ArticleActions
                        article={article}
                        onEdit={onEdit}
                        onDelete={onDelete}
                      />
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        ) : (
          /* Grid View */
          <div className="grid gap-5 sm:grid-cols-2 xl:grid-cols-3">
            {filteredArticles.map((article) => (
              <Card key={article.id} className="group overflow-hidden">
                <div className="relative aspect-video overflow-hidden bg-muted">
                  <ArticleCover
                    src={article.cover_image}
                    alt={article.title}
                    className="size-full object-cover transition-transform duration-300 group-hover:scale-105"
                  />

                  <div className="absolute right-3 top-3">
                    <StatusBadge status={article.status} />
                  </div>
                </div>

                <CardContent className="space-y-4 p-4">
                  <div className="space-y-2">
                    <h3 className="line-clamp-2 font-semibold leading-7">
                      {article.title}
                    </h3>

                    <p className="line-clamp-2 text-sm leading-6 text-muted-foreground">
                      {article.excerpt}
                    </p>
                  </div>

                  <div className="flex flex-wrap gap-1.5">
                    {article.categories.slice(0, 3).map((category) => (
                      <Badge
                        key={category.id}
                        variant="secondary"
                        className="text-xs"
                      >
                        {category.title}
                      </Badge>
                    ))}
                  </div>

                  <div className="flex items-center justify-between border-t pt-3 text-xs text-muted-foreground">
                    <span className="flex items-center gap-1">
                      <Eye className="size-3.5" />
                      {formatNumber(article.view_count)} بازدید
                    </span>

                    <span>{formatDate(article.published_at)}</span>
                  </div>

                  <div className="flex items-center justify-between">
                    <span className="text-xs text-muted-foreground">
                      {article.slug}
                    </span>

                    <ArticleActions
                      article={article}
                      onEdit={onEdit}
                      onDelete={onDelete}
                    />
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        )}
      </CardContent>
    </Card>
  );
}

/* Statistics Card */
function StatCard({
  title,
  value,
  icon,
}: {
  title: string;
  value: number;
  icon: React.ReactNode;
}) {
  return (
    <Card>
      <CardContent className="flex items-center justify-between p-5">
        <div className="space-y-2">
          <p className="text-sm text-muted-foreground">{title}</p>
          <p className="text-2xl font-bold">{formatNumber(value)}</p>
        </div>

        <div className="rounded-lg bg-muted p-3 text-muted-foreground">
          {icon}
        </div>
      </CardContent>
    </Card>
  );
}

/* Status Badge */
function StatusBadge({ status }: { status: ArticleStatus }) {
  const config = statusConfig[status];

  return <Badge variant={config.variant}>{config.label}</Badge>;
}

/* Article Actions */
function ArticleActions({
  article,
  onEdit,
  onDelete,
}: {
  article: Article;
  onEdit?: (article: Article) => void;
  onDelete?: (article: Article) => void;
}) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button variant="ghost" size="icon">
            <MoreHorizontal className="size-4" />
          </Button>
        }
      />

      <DropdownMenuContent align="end">
        <DropdownMenuItem onClick={() => onEdit?.(article)}>
          <Pencil className="ml-2 size-4" />
          ویرایش مقاله
        </DropdownMenuItem>

        <DropdownMenuItem
          className="text-destructive focus:text-destructive"
          onClick={() => onDelete?.(article)}
        >
          <Trash2 className="ml-2 size-4" />
          حذف مقاله
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

ArticlesPage.layout = [MainLayout, DashboardLayout];
