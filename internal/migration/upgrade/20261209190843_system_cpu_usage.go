package upgrade

import (
	"github.com/jmoiron/sqlx"
	"github.com/open-cmi/gobase/essential/sqldb"
)

// CPUUsageInstance migrate
type CPUUsageInstance struct {
}

// Up up migrate
func (mi CPUUsageInstance) Up(db *sqlx.DB) error {
	sqlClause := `DROP TABLE IF EXISTS system_cpu_usage`
	_, err := db.Exec(sqlClause)
	return err
}

// Down down migrate
func (mi CPUUsageInstance) Down(db *sqlx.DB) error {
	return nil
}

func init() {
	sqldb.RegisterUpgrade(&sqldb.SeqInfo{
		Seq:         "20261209190843",
		Description: "system_cpu_usage",
		Ext:         "go",
		Instance:    CPUUsageInstance{},
		PruneSeqs:   []string{"20240725190843"},
	})
}
