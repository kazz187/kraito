package jetdb

import _ "embed"

//go:embed schema.sql
var schemaSQL string

func Migrate(j *Jet) error {
	_, err := j.db.Exec(schemaSQL)
	return err
}
