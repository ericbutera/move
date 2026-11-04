package activity

import "errors"

var ErrMutationInProgress = errors.New("an activity change is already in progress; retry shortly")
