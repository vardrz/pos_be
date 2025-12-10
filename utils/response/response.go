package response

type WebResponse struct {
	Status bool        `json:"status"`
	Error  interface{} `json:"error"` // string or null
	Count  *int64      `json:"count,omitempty"`
	Data   interface{} `json:"data"` // data or null
}

func Success(data interface{}) WebResponse {
	return WebResponse{
		Status: true,
		Error:  nil,
		Data:   data,
	}
}

func SuccessWithCount(data interface{}, count int64) WebResponse {
	return WebResponse{
		Status: true,
		Error:  nil,
		Count:  &count,
		Data:   data,
	}
}

func Error(err string) WebResponse {
	return WebResponse{
		Status: false,
		Error:  err,
		Data:   nil,
	}
}
