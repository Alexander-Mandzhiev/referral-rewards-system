package model

const (
	PgUniqueViolation     = "23505" // Unique violation - нарушение уникального ограничения
	PgForeignKeyViolation = "23503" // Foreign key violation - нарушение внешнего ключа
	PgNotNullViolation    = "23502" // Not null violation - нарушение ограничения NOT NULL
	PgCheckViolation      = "23514" // Check violation - нарушение CHECK ограничения
)
