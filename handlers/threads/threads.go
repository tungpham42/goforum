package threads

import (
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewThread struct {
	CategoryID int64  `json:"category_id"`
	Title      string `json:"title"`
	Body       string `json:"body"`
}

func (f *NewThread) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CategoryID, rule.Required),
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.Body, rule.Required, rule.Max(10000)),
	)
}

type NewReply struct {
	Body string `json:"body"`
}

func (f *NewReply) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(10000)))
}

func Index(r *web.Request) *web.Response {
	threads, err := model.Query[models.Thread]().With("user", "category").WithCount("replies").
		OrderByDesc("updated_at").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	categories, err := allCategories(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("threads.index", struct {
		Threads, Categories any
		Heading             string
	}{threads, categories, "Latest discussions"})
}

func Category(r *web.Request) *web.Response {
	category, err := model.Query[models.Category]().Find(r, r.PathValue("category"))
	if err != nil {
		return web.Fail(err)
	}

	threads, err := model.Query[models.Thread]().With("user", "category").WithCount("replies").
		WhereEq("category_id", category.ID).OrderByDesc("updated_at").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	categories, err := allCategories(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("threads.index", struct {
		Threads, Categories any
		Heading             string
	}{threads, categories, category.Name})
}

func Create(r *web.Request) *web.Response {
	categories, err := allCategories(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("threads.create", struct{ Categories any }{categories})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewThread]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Query[models.Category]().Find(r, form.CategoryID); err != nil {
		return web.Fail(err)
	}

	thread := models.Thread{
		UserID:     models.CurrentUser(r).ID,
		CategoryID: form.CategoryID,
		Title:      form.Title,
		Body:       form.Body,
	}
	if err := model.Create(r, &thread); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("threads.show", &thread)
}

func Show(r *web.Request) *web.Response {
	thread, err := model.Query[models.Thread]().With("user", "category").Find(r, r.PathValue("thread"))
	if err != nil {
		return web.Fail(err)
	}

	replies, err := model.Query[models.Reply]().With("user").
		WhereEq("thread_id", thread.ID).OrderBy("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	return web.View("threads.show", struct {
		Thread  models.Thread
		Replies any
		Owner   bool
	}{thread, replies, user != nil && user.ID == thread.UserID})
}

func Reply(r *web.Request) *web.Response {
	thread, err := model.Query[models.Thread]().Find(r, r.PathValue("thread"))
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewReply]()
	if err != nil {
		return web.Fail(err)
	}

	reply := models.Reply{UserID: models.CurrentUser(r).ID, ThreadID: thread.ID, Body: form.Body}
	if err := model.Create(r, &reply); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &thread, db.Values{"updated_at": time.Now()}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("threads.show", &thread)
}

func Destroy(r *web.Request) *web.Response {
	thread, err := model.Query[models.Thread]().Find(r, r.PathValue("thread"))
	if err != nil {
		return web.Fail(err)
	}

	if thread.UserID != models.CurrentUser(r).ID {
		return web.Abort(http.StatusForbidden)
	}

	if err := model.Delete(r, &thread); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

func allCategories(r *web.Request) ([]models.Category, error) {
	return model.Query[models.Category]().OrderBy("id").Get(r)
}
