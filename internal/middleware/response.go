package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sukruozdemir/chartwise-api-go/internal/dto"
)

// ResponseWriter wraps gin.ResponseWriter to capture response
type ResponseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *ResponseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// ResponseMiddleware wraps all responses in a consistent format
func Response() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only wrap JSON responses
		if !isJSONRequest(c) {
			c.Next()
			return
		}

		// Replace response writer
		blw := &ResponseWriter{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
		}
		c.Writer = blw

		// Process request
		c.Next()

		// Skip wrapping for already wrapped responses and file downloads
		if c.Writer.Header().Get("X-Skip-Response-Wrapper") == "true" ||
			c.Writer.Header().Get("Content-Type") == "application/octet-stream" {
			return
		}

		// Wrap successful responses
		statusCode := c.Writer.Status()
		if statusCode >= 200 && statusCode < 300 {
			wrapSuccessResponse(c, blw)
		} else if statusCode >= 400 {
			wrapErrorResponse(c, blw)
		}
	}
}

func wrapSuccessResponse(c *gin.Context, rw *ResponseWriter) {
	var data interface{}

	// Try to unmarshal the response body
	if rw.body.Len() > 0 {
		// Check if already wrapped
		var existing dto.SuccessResponse
		if err := json.Unmarshal(rw.body.Bytes(), &existing); err == nil && existing.Success {
			return // Already wrapped, don't double wrap
		}

		// Try to parse as JSON
		if err := json.Unmarshal(rw.body.Bytes(), &data); err != nil {
			// If it's not valid JSON, treat it as string
			data = rw.body.String()
		}
	}

	// Create wrapped response
	response := dto.SuccessResponse{
		Success: true,
		Message: getSuccessMessage(c.Writer.Status()),
		Data:    data,
	}

	// Clear previous response
	c.Writer.Header().Del("Content-Length")
	rw.body.Reset()

	// Write wrapped response
	c.JSON(c.Writer.Status(), response)
}

func wrapErrorResponse(c *gin.Context, rw *ResponseWriter) {
	statusCode := c.Writer.Status()

	// Check if it's already an error response
	if rw.body.Len() > 0 {
		var existing gin.H
		if err := json.Unmarshal(rw.body.Bytes(), &existing); err == nil {
			// Check if it already has error structure
			if _, hasError := existing["error"]; hasError {
				return // Already formatted as error
			}
		}
	}

	// Create error response
	errResponse := dto.ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: getHTTPErrorMessage(statusCode),
	}

	// Try to extract message from response body
	if rw.body.Len() > 0 {
		var existing map[string]interface{}
		if err := json.Unmarshal(rw.body.Bytes(), &existing); err == nil {
			if msg, ok := existing["message"]; ok {
				errResponse.Message = msg.(string)
			}
		}
	}

	// Clear previous response
	c.Writer.Header().Del("Content-Length")
	rw.body.Reset()

	// Write error response
	c.JSON(statusCode, errResponse)
}

func isJSONRequest(c *gin.Context) bool {
	contentType := c.Request.Header.Get("Content-Type")
	accept := c.Request.Header.Get("Accept")

	return len(contentType) > 0 || accept == "" || accept == "*/*" || len(accept) == 0 ||
		bytes.Contains([]byte(accept), []byte("application/json"))
}

func getSuccessMessage(statusCode int) string {
	switch statusCode {
	case http.StatusOK:
		return "Success"
	case http.StatusCreated:
		return "Resource created successfully"
	case http.StatusAccepted:
		return "Request accepted"
	case http.StatusNoContent:
		return "Success"
	default:
		return "Success"
	}
}

func getHTTPErrorMessage(statusCode int) string {
	switch statusCode {
	case http.StatusBadRequest:
		return "Invalid request"
	case http.StatusUnauthorized:
		return "Unauthorized"
	case http.StatusForbidden:
		return "Forbidden"
	case http.StatusNotFound:
		return "Resource not found"
	case http.StatusConflict:
		return "Conflict"
	case http.StatusTooManyRequests:
		return "Too many requests"
	case http.StatusInternalServerError:
		return "Internal server error"
	case http.StatusServiceUnavailable:
		return "Service unavailable"
	case http.StatusGatewayTimeout:
		return "Gateway timeout"
	default:
		return http.StatusText(statusCode)
	}
}

// SkipResponseWrapper skips wrapping for this response
func SkipResponseWrapper(c *gin.Context) {
	c.Writer.Header().Set("X-Skip-Response-Wrapper", "true")
}
