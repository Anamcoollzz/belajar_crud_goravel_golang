package tests

import (
	"github.com/goravel/framework/testing"

	"belajar_crud_api_golang/bootstrap"
)

func init() {
	bootstrap.Boot()
}

type TestCase struct {
	testing.TestCase
}
