package assets

import (
	"strings"

	"github.com/ananthakumaran/paisa/internal/model/posting"
	"github.com/ananthakumaran/paisa/internal/query"
	"github.com/ananthakumaran/paisa/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetStocksByFile is the Assets balance table for Assets:Stocks, grouped as
// <ledger file>:<stock path> so each ledger file rolls up its own stocks.
func GetStocksByFile(db *gorm.DB) gin.H {
	postings := query.Init(db).Like("Assets:Stocks:%", "Income:CapitalGains:%").All()
	postings = service.PopulateMarketPrice(db, postings)

	grouped := make(map[string][]posting.Posting)
	leaves := make(map[string]bool)
	for _, p := range postings {
		account := p.Account
		if service.IsCapitalGains(p) {
			account = service.CapitalGainsSourceAccount(account)
		}
		parts := append([]string{p.FileName}, strings.Split(account, ":")[2:]...)
		leaves[strings.Join(parts, ":")] = true
		for i := 1; i <= len(parts); i++ {
			key := strings.Join(parts[:i], ":")
			grouped[key] = append(grouped[key], p)
		}
	}

	result := make(map[string]AssetBreakdown)
	for key, ps := range grouped {
		result[key] = ComputeBreakdown(db, ps, leaves[key], key)
	}
	return gin.H{"asset_breakdowns": result}
}
