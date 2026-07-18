package response

import (
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

// PaginationMetadata represents standard pagination response metadata (Rule 116/117)
type PaginationMetadata struct {
	CurrentPage int   `json:"current_page"`
	LastPage    int   `json:"last_page"`
	PerPage     int   `json:"per_page"`
	Total       int64 `json:"total"`
	From        int   `json:"from"`
	To          int   `json:"to"`
	HasNext     bool  `json:"has_next"`
	HasPrevious bool  `json:"has_previous"`
}

// MetaEnvelope represents standard meta metadata envelope
type MetaEnvelope struct {
	Pagination *PaginationMetadata `json:"pagination,omitempty"`
	RequestID  string              `json:"request_id"`
	Timestamp  string              `json:"timestamp"`
	Debug      interface{}         `json:"debug,omitempty"` // Only exposed when APP_DEBUG=true
}

// ResponseEnvelope represents standardized API response structure (Rule 69/116)
type ResponseEnvelope struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    interface{}  `json:"data"`
	Meta    MetaEnvelope `json:"meta"`
	Errors  interface{}  `json:"errors"`
}

// isDebugMode returns true when APP_DEBUG environment variable is "true"
func isDebugMode() bool {
	return os.Getenv("APP_DEBUG") == "true"
}


// GetRequestID gets request_id from gin context
func GetRequestID(c *gin.Context) string {
	if val, exists := c.Get("RequestID"); exists {
		if str, ok := val.(string); ok {
			return str
		}
	}
	// Fallback to headers
	if rid := c.Writer.Header().Get("X-Request-ID"); rid != "" {
		return rid
	}
	return ""
}

// Success JSON sends a standard success API response
func Success(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, ResponseEnvelope{
		Success: true,
		Message: message,
		Data:    data,
		Meta: MetaEnvelope{
			RequestID: GetRequestID(c),
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		},
		Errors: nil,
	})
}

// DebugSuccess sends a success response with an extra debug field in meta.
// The debug field is only included when APP_DEBUG=true.
func DebugSuccess(c *gin.Context, status int, message string, data interface{}, debug interface{}) {
	var debugInfo interface{}
	if isDebugMode() {
		debugInfo = debug
	}
	c.JSON(status, ResponseEnvelope{
		Success: true,
		Message: message,
		Data:    data,
		Meta: MetaEnvelope{
			RequestID: GetRequestID(c),
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Debug:     debugInfo,
		},
		Errors: nil,
	})
}

// SuccessPaginated JSON sends a standard paginated success API response (Rule 116)
func SuccessPaginated(c *gin.Context, status int, message string, data interface{}, page, limit int, total int64) {
	lastPage := int(total / int64(limit))
	if total%int64(limit) > 0 {
		lastPage++
	}
	if lastPage == 0 {
		lastPage = 1
	}

	from := (page-1)*limit + 1
	if total == 0 {
		from = 0
	}
	to := page * limit
	if int64(to) > total {
		to = int(total)
	}

	pagination := &PaginationMetadata{
		CurrentPage: page,
		LastPage:    lastPage,
		PerPage:     limit,
		Total:       total,
		From:        from,
		To:          to,
		HasNext:     page < lastPage,
		HasPrevious: page > 1,
	}

	c.JSON(status, ResponseEnvelope{
		Success: true,
		Message: message,
		Data:    data,
		Meta: MetaEnvelope{
			Pagination: pagination,
			RequestID:  GetRequestID(c),
			Timestamp:  time.Now().UTC().Format(time.RFC3339),
		},
		Errors: nil,
	})
}

// Error JSON sends standard error API response (Rule 70/76)
func Error(c *gin.Context, status int, message string, errCode string, errors interface{}) {
	c.JSON(status, ResponseEnvelope{
		Success: false,
		Message: message,
		Data:    nil,
		Meta: MetaEnvelope{
			RequestID: GetRequestID(c),
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		},
		Errors: map[string]interface{}{
			"code":    errCode,
			"details": errors,
		},
	})
}

// DebugError sends an error response with an extra debug field in meta.
// The debug field is only included when APP_DEBUG=true.
func DebugError(c *gin.Context, status int, message string, errCode string, errors interface{}, debug interface{}) {
	var debugInfo interface{}
	if isDebugMode() {
		debugInfo = debug
	}
	c.JSON(status, ResponseEnvelope{
		Success: false,
		Message: message,
		Data:    nil,
		Meta: MetaEnvelope{
			RequestID: GetRequestID(c),
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Debug:     debugInfo,
		},
		Errors: map[string]interface{}{
			"code":    errCode,
			"details": errors,
		},
	})
}
