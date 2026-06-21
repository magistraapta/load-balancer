package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"load-balancer-backend/app/facades"
)

type M20260613084353AddPost struct{}

// Signature The unique signature for the migration.
func (r *M20260613084353AddPost) Signature() string {
	return "20260613084353_add_post"
}

// Up Run the migrations.
func (r *M20260613084353AddPost) Up() error {
	if facades.Schema().HasTable("posts") {
		return nil
	}

	return facades.Schema().Create("posts", func(table schema.Blueprint) {
		table.Uuid("id")
		table.Primary("id")
		table.Uuid("user_id")
		table.Foreign("user_id").References("id").On("users").CascadeOnDelete()
		table.String("title")
		table.LongText("body").Nullable()
		table.Timestamps()
		table.SoftDeletes()
	})
}

// Down Reverse the migrations.
func (r *M20260613084353AddPost) Down() error {
	return facades.Schema().DropIfExists("posts")
}
