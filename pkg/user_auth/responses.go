package userauth

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Errors  interface{} `json:"errors"`
	Data    interface{} `json:"data"`
}

func ErrorsResponsesByCode(code int, message string, errCode int, data interface{}) Response {

	return Response{
		Code:    code,
		Message: message,
		Errors:  errCode,
		Data:    data,
	}
}

const TooManyRequests = 429001
