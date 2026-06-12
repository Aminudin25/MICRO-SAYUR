package response

type DefaultResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type DefaultWithPaginationResponse struct {
	Message    string      `json:"message"`
	Data       interface{} `json:"data"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

//Kenapa pagination dibuat pointer? karena pagination itu optional, jadi kalau tidak ada pagination, maka nil saja

type Pagination struct {
	Page       int64 `json:"page"`
	TotalData  int64 `json:"total_data"`
	Limit      int64 `json:"limit_page"`
	TotalPages int64 `json:"total_pages"`
}
