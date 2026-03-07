package response

type DefaultResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type DefaultPaginationResponse struct {
	Message    string      `json:"message"`
	Data       interface{} `json:"data"`
	Pagination struct {
		Page       int64 `json:"page"`
		TotalData  int64 `json:"total_data"`
		PerPage    int64 `json:"per_page"`
		TotalPages int64 `json:"total_pages"`
	}
}
