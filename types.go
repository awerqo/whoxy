package main

// ResponseMicro - https://www.whoxy.com/sample/reverseWhoisMicro.json
type ResponseMicro struct {
	Status           int              `json:"status"`
	StatusReason     string           `json:"status_reason"` // undocumented field added by whoxy when err
	ApiQuery         string           `json:"api_query"`
	SearchIdentifier SearchIdentifier `json:"search_identifier"`
	TotalPages       int              `json:"total_pages"`
	CurrentPage      int              `json:"current_page"`
	SearchResult     SearchResult     `json:"search_result"`
	ApiExecutionTime float64          `json:"api_execution_time"`
}

type SearchIdentifier struct {
	Email   string `json:"email"`
	Company string `json:"company"`
	Name    string `json:"name"`
	Keyword string `json:"keyword"`
}

type SearchResult []struct {
	Num           int    `json:"num"`
	DomainName    string `json:"domain_name"`
	QueryTime     string `json:"query_time"`
	CreateDate    string `json:"create_date"`
	UpdateDate    string `json:"update_date"`
	ExpiryDate    string `json:"expiry_date"`
	RegistrarName string `json:"registrar_name"`
}

// ResponseDomains - www.whoxy.com/sample/reverseWhoisDomains.json
// This mode can only be used with the "keyword" search identifier.
type ResponseDomains struct {
	Status           int    `json:"status"`
	StatusReason     string `json:"status_reason"` // undocumented field added by whoxy when err
	ApiQuery         string `json:"api_query"`
	SearchIdentifier SearchIdentifier
	TotalPages       int     `json:"total_pages"`
	CurrentPage      int     `json:"current_page"`
	DomainNames      string  `json:"domain_names"`
	ApiExecutionTime float64 `json:"api_execution_time"`
}
