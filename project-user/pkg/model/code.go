package model

import (
	"test.com/project-user/project-common/errs"
)

var (
	IllegalMobile = errs.NewBError(2001, "illegal mobile")
)
