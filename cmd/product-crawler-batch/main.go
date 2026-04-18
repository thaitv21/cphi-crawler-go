package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"golang.org/x/net/html"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"cphi-crawler/internal/config"
	"cphi-crawler/internal/database"
	"cphi-crawler/internal/model"
	"cphi-crawler/pkg/logger"
)

func main() {
	workers := flag.Int("workers", 5, "number of concurrent workers")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	l := logger.New(cfg.LogLevel)

	db, err := database.New(cfg.DB)
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	var exhibitors []model.Exhibitor
	err = db.Where("homepage LIKE ? AND products_crawled_at IS NULL", "%pharmasources.com%").
		Order("id").
		Find(&exhibitors).Error
	if err != nil {
		log.Fatalf("query: %v", err)
	}

	l.Infof("found %d exhibitors to crawl (workers: %d)", len(exhibitors), *workers)

	jobs := make(chan model.Exhibitor, *workers*2)

	// feed jobs
	go func() {
		defer close(jobs)
		for _, ex := range exhibitors {
			select {
			case <-ctx.Done():
				return
			case jobs <- ex:
			}
		}
	}()

	// worker pool
	done := make(chan struct{})
	results := make(chan result, *workers*2)

	for i := 0; i < *workers; i++ {
		go func() {
			for ex := range jobs {
				if ctx.Err() != nil {
					return
				}
				n, err := crawlExhibitor(db, ex)
				results <- result{id: ex.ID, name: ex.CompanyNameEn, count: n, err: err}

				// random jitter 500ms–1.5s between requests
				jitter := 500 + rand.Intn(1000)
				select {
				case <-ctx.Done():
					return
				case <-time.After(time.Duration(jitter) * time.Millisecond):
				}
			}
		}()
	}

	// collect results
	go func() {
		completed := 0
		total := len(exhibitors)
		for r := range results {
			completed++
			if r.err != nil {
				l.Errorf("[%d/%d] id=%d %s: %v", completed, total, r.id, r.name, r.err)
			} else {
				l.Infof("[%d/%d] id=%d %s: %d products", completed, total, r.id, r.name, r.count)
			}
			if completed == total {
				close(done)
				return
			}
		}
	}()

	select {
	case <-done:
		l.Info("all done")
	case <-ctx.Done():
		l.Info("interrupted — progress saved, rerun to continue")
	}
}

type result struct {
	id    int64
	name  string
	count int
	err   error
}

func crawlExhibitor(db *gorm.DB, ex model.Exhibitor) (int, error) {
	productURL := strings.TrimRight(ex.Homepage, "/") + "/product"

	products, err := fetchProducts(productURL)
	if err != nil {
		return 0, err
	}

	now := time.Now()

	if len(products) > 0 {
		records := make([]model.ExhibitorProduct, 0, len(products))
		for _, p := range products {
			records = append(records, model.ExhibitorProduct{
				ID:          p.ID,
				ExhibitorID: ex.ID,
				Name:        p.Name,
				CrawledAt:   now,
			})
		}
		err = db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoNothing: true,
		}).Create(&records).Error
		if err != nil {
			return 0, fmt.Errorf("save products: %w", err)
		}
	}

	// mark crawled regardless of product count (some companies have none)
	err = db.Model(&ex).Update("products_crawled_at", now).Error
	if err != nil {
		return 0, fmt.Errorf("update products_crawled_at: %w", err)
	}

	return len(products), nil
}

type product struct {
	ID   int64
	Name string
}

func fetchProducts(url string) ([]product, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return nil, err
	}

	ul := findNode(doc, func(n *html.Node) bool {
		return n.Type == html.ElementNode && n.Data == "ul" && hasClass(n, "company_pro_product")
	})
	if ul == nil {
		return nil, nil
	}

	var products []product
	for li := ul.FirstChild; li != nil; li = li.NextSibling {
		if li.Type != html.ElementNode || li.Data != "li" {
			continue
		}

		// product name from <a class="company_pro_pro_p">
		nameAnchor := findNode(li, func(c *html.Node) bool {
			return c.Type == html.ElementNode && c.Data == "a" && hasClass(c, "company_pro_pro_p")
		})
		// product id from <a class="company_pro_pro_send" data-id="...">
		sendAnchor := findNode(li, func(c *html.Node) bool {
			return c.Type == html.ElementNode && c.Data == "a" && hasClass(c, "company_pro_pro_send")
		})

		if nameAnchor == nil || sendAnchor == nil {
			continue
		}

		name := ""
		if nameAnchor.FirstChild != nil && nameAnchor.FirstChild.Type == html.TextNode {
			name = strings.TrimSpace(nameAnchor.FirstChild.Data)
		}
		id := attrInt64(sendAnchor, "data-id")

		if name != "" && id > 0 {
			products = append(products, product{ID: id, Name: name})
		}
	}

	return products, nil
}

func attrInt64(n *html.Node, key string) int64 {
	for _, a := range n.Attr {
		if a.Key == key {
			var v int64
			fmt.Sscanf(a.Val, "%d", &v)
			return v
		}
	}
	return 0
}

func findNode(root *html.Node, match func(*html.Node) bool) *html.Node {
	queue := []*html.Node{root}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if match(n) {
			return n
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			queue = append(queue, c)
		}
	}
	return nil
}

func hasClass(n *html.Node, cls string) bool {
	for _, a := range n.Attr {
		if a.Key == "class" {
			for _, c := range strings.Fields(a.Val) {
				if c == cls {
					return true
				}
			}
		}
	}
	return false
}
