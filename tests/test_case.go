package tests

import (
	"github.com/goravel/framework/testing"

	"load-balancer-backend/bootstrap"
)

func init() {
	bootstrap.Boot()
}

type TestCase struct {
	testing.TestCase
}
