package consts

const (
	ErrnoSuccess                = 0
	ErrnoUnknownError           = 1
	ErrornoBindRequestError     = 1000
	ErrornoRequestValidateError = 1001
)

var ErrMsg = map[int]string{
	ErrnoSuccess:                "success",
	ErrnoUnknownError:           "unknown error",
	ErrornoBindRequestError:     "bind request error",
	ErrornoRequestValidateError: "request validate error",
}
