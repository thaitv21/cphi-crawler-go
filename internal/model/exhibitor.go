package model

import "time"

// Exhibitor represents one company booth at a CPHI exhibition.
type Exhibitor struct {
	ID             int64  `gorm:"primaryKey"`
	ExhibitionID   int    `gorm:"index"`
	ExhibitionName string

	// Booth info
	CompanyID  int64  `gorm:"index"`
	MemberID   int64
	BoothNo    string
	HallNo     string
	BoothArea  float64
	CategoryEn string // exhibition area classification (English)
	CateEn     string // product category (English)

	// Company identity
	CompanyName   string
	CompanyNameEn string

	// Location
	Country   string
	CountryEn string
	Province  string
	City      string
	Address   string

	// Contact
	Telephone  string
	Email      string
	WebsiteURL string
	Homepage   string

	// Profile
	Introduction string `gorm:"type:text"`
	EmployeeNo   string
	YearFounded  string
	AnnualSales  string

	CrawledAt          time.Time
	ProductsCrawledAt  *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
