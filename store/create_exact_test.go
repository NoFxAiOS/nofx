package store

import (
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func createExactDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "exact.db")), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&Trader{}, &Strategy{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func storedTraderFlags(t *testing.T, db *gorm.DB, id string) (isCrossMargin, showInCompetition bool) {
	t.Helper()
	var row Trader
	if err := db.Where("id = ?", id).First(&row).Error; err != nil {
		t.Fatalf("read trader %s: %v", id, err)
	}
	return row.IsCrossMargin, row.ShowInCompetition
}

// A trader created as hidden, or with isolated margin, must be stored that
// way. Both columns default to true, and a plain Create drops a false.
func TestTraderCreateExactStoresFalseFlags(t *testing.T) {
	db := createExactDB(t)
	traders := NewTraderStore(db)
	cases := []struct {
		id                 string
		cross, competition bool
	}{
		{"hidden-isolated", false, false},
		{"hidden-cross", true, false},
		{"shown-isolated", false, true},
		{"shown-cross", true, true},
	}
	for _, c := range cases {
		trader := &Trader{ID: c.id, UserID: "owner", Name: c.id, AIModelID: "model", ExchangeID: "exchange",
			IsCrossMargin: c.cross, ShowInCompetition: c.competition}
		if err := traders.CreateExact(trader); err != nil {
			t.Fatalf("%s: create: %v", c.id, err)
		}
		if trader.IsCrossMargin != c.cross || trader.ShowInCompetition != c.competition {
			t.Fatalf("%s: struct after create: cross=%t competition=%t", c.id, trader.IsCrossMargin, trader.ShowInCompetition)
		}
		cross, competition := storedTraderFlags(t, db, c.id)
		if cross != c.cross || competition != c.competition {
			t.Fatalf("%s: stored cross=%t competition=%t, want cross=%t competition=%t", c.id, cross, competition, c.cross, c.competition)
		}
	}
	ids, err := traders.PublicTraderIDs()
	if err != nil {
		t.Fatalf("public trader ids: %v", err)
	}
	listed := map[string]bool{}
	for _, id := range ids {
		listed[id] = true
	}
	if listed["hidden-isolated"] || listed["hidden-cross"] || !listed["shown-isolated"] || !listed["shown-cross"] {
		t.Fatalf("public trader ids: %v", ids)
	}
}

// Callers that leave the flags unset keep the column defaults.
func TestTraderCreateKeepsColumnDefaults(t *testing.T) {
	db := createExactDB(t)
	if err := NewTraderStore(db).Create(&Trader{ID: "unset", UserID: "owner", Name: "unset", AIModelID: "model", ExchangeID: "exchange"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if cross, competition := storedTraderFlags(t, db, "unset"); !cross || !competition {
		t.Fatalf("defaults: cross=%t competition=%t", cross, competition)
	}
}

func TestStrategyCreateExactStoresHiddenConfig(t *testing.T) {
	db := createExactDB(t)
	strategies := NewStrategyStore(db)
	for id, visible := range map[string]bool{"hidden": false, "visible": true} {
		strategy := &Strategy{ID: id, UserID: "owner", Name: id, IsPublic: true, ConfigVisible: visible, Config: "{}"}
		if err := strategies.CreateExact(strategy); err != nil {
			t.Fatalf("%s: create: %v", id, err)
		}
		if strategy.ConfigVisible != visible {
			t.Fatalf("%s: struct after create: config_visible=%t", id, strategy.ConfigVisible)
		}
		var row Strategy
		if err := db.Where("id = ?", id).First(&row).Error; err != nil {
			t.Fatalf("%s: read: %v", id, err)
		}
		if row.ConfigVisible != visible {
			t.Fatalf("%s: stored config_visible=%t, want %t", id, row.ConfigVisible, visible)
		}
	}
}
