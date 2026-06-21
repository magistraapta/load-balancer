package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"load-balancer-backend/app/facades"
)

type M20260613084352CreateUsersTable struct{}

// Signature The unique signature for the migration.
func (r *M20260613084352CreateUsersTable) Signature() string {
	return "20260613084352_create_users_table"
}

// Up Run the migrations.
func (r *M20260613084352CreateUsersTable) Up() error {
	if !facades.Schema().HasTable("users") {
		return facades.Schema().Create("users", func(table schema.Blueprint) {
			table.Uuid("id")
			table.Primary("id")
			table.String("username")
			table.String("email")
			table.Unique("username")
			table.Unique("email")
			table.String("password")
			table.Timestamps()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260613084352CreateUsersTable) Down() error {
	return facades.Schema().DropIfExists("users")
}
