package constants

type ContextKey string

const (
	RequestIDKey     ContextKey = "RequestID"
	CorrelationIDKey ContextKey = "CorrelationID"
	UserIDKey        ContextKey = "UserID"
	UserUUIDKey      ContextKey = "UserUUID"
	UserRolesKey     ContextKey = "UserRoles"
)
