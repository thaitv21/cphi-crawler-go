package cphi

// ListResponse is the top-level API response from /api/front/index.
type ListResponse struct {
	Count int          `json:"count"`
	Data  PaginatedData `json:"data"`
}

type PaginatedData struct {
	CurrentPage int        `json:"current_page"`
	Data        []Exhibitor `json:"data"`
}

type Exhibitor struct {
	ID             int64   `json:"id"`
	ExhibitionID   int     `json:"exhibition_id"`
	ExhibitionName string  `json:"exhibition_name"`
	CompanyID      int64   `json:"company_id"`
	MemberID       int64   `json:"member_id"`
	BoothNo        string  `json:"booth_no"`
	HallNo         string  `json:"hall_no"`
	BoothArea      float64 `json:"booth_area"`
	CategoryEn     string  `json:"exhibition_area_classification_name_en"`
	CateEn         string  `json:"cate_en"`
	CountryEn      string  `json:"country_en"`
	Homepage       string  `json:"homepage_en"`
	CCCompanyName  string  `json:"cc_company_name"`
	CCCompanyNameEn string `json:"cc_company_name_en"`
	Company        *Company `json:"company"`
}

type Company struct {
	CompanyName   string `json:"company_name"`
	CompanyNameEn string `json:"company_name_en"`
	Telephone     string `json:"company_telephone"`
	Country       string `json:"country"`
	Province      string `json:"province"`
	City          string `json:"city"`
	Address       string `json:"detail_address"`
	Email         string `json:"email"`
	WebsiteURL    string `json:"website_url"`
	Introduction  string `json:"introduction"`
	EmployeeNo    string `json:"employee_no"`
	Year          string `json:"year"`
	AnnualSales   string `json:"annual_sales"`
}
