package migrations

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

func createForumTables(ctx context.Context) error {
	err := schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("description")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "threads", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("category_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Text("body")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "replies", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("thread_id").Constrained().CascadeOnDelete()
		table.Text("body")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	for _, category := range []models.Category{
		{Name: "General", Description: "Anything that doesn’t fit elsewhere."},
		{Name: "Help", Description: "Ask a question and get unstuck."},
		{Name: "Show and tell", Description: "Share what you’ve made."},
	} {
		if err := model.Create(ctx, &category); err != nil {
			return err
		}
	}

	return nil
}
