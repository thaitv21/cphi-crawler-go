package crawler

import (
	"context"
	"math"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"cphi-crawler/internal/config"
	"cphi-crawler/internal/cphi"
	"cphi-crawler/internal/model"
	"cphi-crawler/pkg/logger"
)

const pageLimit = 50

type Crawler struct {
	cfg    *config.Config
	logger *logger.Logger
	db     *gorm.DB
	client *cphi.Client
}

func New(cfg *config.Config, l *logger.Logger, db *gorm.DB) *Crawler {
	return &Crawler{
		cfg:    cfg,
		logger: l,
		db:     db,
		client: cphi.NewClient(cfg.CphiCookies),
	}
}

func (c *Crawler) Run(ctx context.Context) error {
	// Fetch first page to get total count
	first, err := c.client.FetchPage(1, pageLimit)
	if err != nil {
		return err
	}

	total := first.Count
	pages := int(math.Ceil(float64(total) / float64(pageLimit)))
	c.logger.Infof("total exhibitors: %d, pages: %d", total, pages)

	if err := c.savePage(first.Data.Data); err != nil {
		return err
	}

	for page := 2; page <= pages; page++ {
		select {
		case <-ctx.Done():
			c.logger.Info("crawler interrupted")
			return nil
		default:
		}

		resp, err := c.client.FetchPage(page, pageLimit)
		if err != nil {
			c.logger.Errorf("page %d error: %v", page, err)
			time.Sleep(3 * time.Second)
			continue
		}

		if err := c.savePage(resp.Data.Data); err != nil {
			c.logger.Errorf("save page %d error: %v", page, err)
		}

		c.logger.Infof("page %d/%d saved (%d records)", page, pages, len(resp.Data.Data))
		time.Sleep(500 * time.Millisecond) // be polite
	}

	c.logger.Info("crawl complete")
	return nil
}

func (c *Crawler) savePage(items []cphi.Exhibitor) error {
	if len(items) == 0 {
		return nil
	}

	records := make([]model.Exhibitor, 0, len(items))
	now := time.Now()

	for _, it := range items {
		rec := model.Exhibitor{
			ID:             it.ID,
			ExhibitionID:   it.ExhibitionID,
			ExhibitionName: it.ExhibitionName,
			CompanyID:      it.CompanyID,
			MemberID:       it.MemberID,
			BoothNo:        it.BoothNo,
			HallNo:         it.HallNo,
			BoothArea: it.BoothArea,
			CategoryEn:     it.CategoryEn,
			CateEn:         it.CateEn,
			CountryEn:      it.CountryEn,
			Homepage:       it.Homepage,
			CompanyName:    it.CCCompanyName,
			CompanyNameEn:  it.CCCompanyNameEn,
			CrawledAt:      now,
		}

		if it.Company != nil {
			co := it.Company
			rec.CompanyName = coalesce(co.CompanyName, rec.CompanyName)
			rec.CompanyNameEn = coalesce(co.CompanyNameEn, rec.CompanyNameEn)
			rec.Telephone = co.Telephone
			rec.Country = co.Country
			rec.Province = co.Province
			rec.City = co.City
			rec.Address = co.Address
			rec.Email = co.Email
			rec.WebsiteURL = co.WebsiteURL
			rec.Introduction = co.Introduction
			rec.EmployeeNo = co.EmployeeNo
			rec.YearFounded = co.Year
			rec.AnnualSales = co.AnnualSales
		}

		records = append(records, rec)
	}

	return c.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoNothing: true,
	}).Create(&records).Error
}

func coalesce(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
