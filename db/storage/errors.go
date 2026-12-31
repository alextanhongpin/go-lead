package storage

import (
	"github.com/alextanhongpin/dbtx/postgres/violations"
)

func IsUniqueViolation(err error) bool     { return violations.IsUnique(err) }
func IsCheckViolation(err error) bool      { return violations.IsCheck(err) }
func IsForeignKeyViolation(err error) bool { return violations.IsForeignKey(err) }

// ConstraintName returns the violated constraint's name, or "".
func ConstraintName(err error) string {
	if pqErr, ok := violations.As(err); ok {
		return pqErr.Constraint
	}
	return ""
}
