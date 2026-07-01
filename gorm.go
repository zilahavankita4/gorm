package gorm

import (
	"fmt"
)

// Transaction executes the function in a transaction
func (db *DB) Transaction(fc func(tx *DB) error) (err error) {
	panicked := true
	tx := db.Begin()
	defer func() {
		if panicked || err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit().Error
		}
	}()

	defer func() {
		if r := recover(); r != nil {
			panicked = true
			panic(r)
		}
	}()

	panicked = false
	return fc(tx)
}

// SavePoint creates a savepoint
func (db *DB) SavePoint(name string) *DB {
	return db.Exec("SAVEPOINT " + name)
}

// RollbackTo rolls back to a savepoint
func (db *DB) RollbackTo(name string) *DB {
	return db.Exec("ROLLBACK TO SAVEPOINT " + name)
}