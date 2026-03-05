package main

import "kraito/pkg/infrastructure/jetdb"

func migrate(db *jetdb.Jet) error {
	return jetdb.Migrate(db)
}
