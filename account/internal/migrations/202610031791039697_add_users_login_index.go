package migrations

import (
	"context"
	"database/sql"
)

func upAddUsersLoginIndex(
	ctx context.Context,
	tx *sql.Tx,
) error {
	query := `
	CREATE INDEX idx_users_login ON users (login);
	`

	_, err := tx.Exec(query)

	return err
}

func downAddUsersLoginIndex(
	ctx context.Context,
	tx *sql.Tx,
) error {
	query := `
	DROP INDEX idx_users_login ON users;
	`

	_, err := tx.Exec(query)

	return err
}
