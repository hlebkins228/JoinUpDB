package migrations

import (
	"context"
	"database/sql"
)

func ConfigureReplication(ctx context.Context, db *sql.DB, password string) error {
	var stmt string
	err := db.QueryRowContext(ctx, `
		select format('%s role joinup_replica login replication password %L',
			case when exists (select from pg_roles where rolname = 'joinup_replica')
				then 'alter' else 'create' end, $1::text)`, password).Scan(&stmt)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, stmt)
	return err
}
