package apperror

import "errors"

var ErrWithdrawalAlreadyExists = errors.New("withdrawal already exists")
var NotFound = errors.New("not found")
