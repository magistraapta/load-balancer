package bootstrap

import (
	"github.com/goravel/framework/contracts/database/schema"

	"load-balancer-backend/database/migrations"
)

func Migrations() []schema.Migration {
	return []schema.Migration{
		&migrations.M20210101000001CreateJobsTable{},
		&migrations.M20260613084352CreateUsersTable{},
		&migrations.M20260613080907AddPost{},
	}
}
