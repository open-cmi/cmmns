package upgrade

import (
	"github.com/jmoiron/sqlx"
	"github.com/open-cmi/gobase/essential/sqldb"
)

// MemUsageInstance migrate
type MemUsageInstance struct {
}

// Up up migrate
func (mi MemUsageInstance) Up(db *sqlx.DB) error {
	sqlClause := `DROP TABLE IF EXISTS system_mem_usage`
	_, err := db.Exec(sqlClause)
	return err
}

// Down down migrate
func (mi MemUsageInstance) Down(db *sqlx.DB) error {
	return nil
}

func init() {
	sqldb.RegisterUpgrade(&sqldb.SeqInfo{
		Seq:         "20261209214721",
		Description: "system_mem_usage",
		Ext:         "go",
		Instance:    MemUsageInstance{},
		PruneSeqs:   []string{"20240725214721"},
	})
}
