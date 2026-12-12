package upgrade

import (
	"github.com/jmoiron/sqlx"
	"github.com/open-cmi/gobase/essential/sqldb"
)

// DropLicenseInstance migrate
type DropLicenseInstance struct{}

// Up up migrate
func (mi DropLicenseInstance) Up(db *sqlx.DB) error {
	_, err := db.Exec(`DROP TABLE IF EXISTS license`)
	return err
}

// Down down migrate
func (mi DropLicenseInstance) Down(db *sqlx.DB) error {
	return nil
}

func init() {
	sqldb.RegisterUpgrade(&sqldb.SeqInfo{
		Seq:         "20261211125902",
		Description: "license_drop_table",
		Ext:         "go",
		Instance:    DropLicenseInstance{},
		PruneSeqs:   []string{"20240508050246"},
	})
}
