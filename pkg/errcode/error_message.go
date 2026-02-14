package errcode

var errorMessageMapper = map[int]string{
	Success:                     "",
	InvalidParams:               "Invalid Params",
	NotFound:                    "Not Found",
	PaginationParamsParseFailed: "Pagination Params Parse Failed",
	UserAlreadyExists:           "User Already Exists",
	UserNotFound:                "User Not Found",
	UserDisabled:                "User Is Disabled",
	UserPasswordError:           "Username or Password Incorrect",
}

func GetErrorMessage(code int) string {
	if message, ok := errorMessageMapper[code]; ok {
		return message
	}
	return "Request Failed, no error message"
}
