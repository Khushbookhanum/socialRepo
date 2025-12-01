package casbin

import (
	sqlxadapter "github.com/Blank-Xu/sqlx-adapter"
	"github.com/casbin/casbin/v2"
	"github.com/jmoiron/sqlx"
)

type CasbinImplConfig struct {
	Casbin *casbin.Enforcer
	Db     *sqlx.DB
}

func InitCasbin(Db *sqlx.DB) *casbin.Enforcer {

	if err := Db.Ping(); err != nil {
		panic(err)
	}

	// Initialize an adapter and use it in a Casbin enforcer:
	// The adapter will use the Sqlite3 table name "casbin_rule_test",
	// the default table name is "casbin_rule".
	// If it doesn't exist, the adapter will create it automatically.
	a, err := sqlxadapter.NewAdapter(Db, "casbin_policy")

	if err != nil {
		panic(err)
	}

	enforcer, err := casbin.NewEnforcer("../../../pkg/casbin/authModel.conf", a)
	if err != nil {
		panic(err)
	}

	return enforcer
}
