package errcode

const (
	Success       = 200
	Error         = 900
	InvalidParams = 400
	NotFound      = 404

	PaginationParamsParseFailed = 1001

	// User Errors
	UserAlreadyExists = 2001
	UserNotFound      = 2002
	UserDisabled      = 2003
	UserPasswordError = 2004
)
