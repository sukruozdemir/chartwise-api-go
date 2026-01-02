package utils

import "sync"

// MapHelper provides map utility functions
type MapHelper struct{}

// NewMapHelper creates a new MapHelper instance
func NewMapHelper() *MapHelper {
	return &MapHelper{}
}

// GetString safely extracts a string value from a map
func (h *MapHelper) GetString(m map[string]any, key string) (string, bool) {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str, true
		}
	}
	return "", false
}

// GetBool safely extracts a boolean value from a map
func (h *MapHelper) GetBool(m map[string]any, key string) (bool, bool) {
	if val, ok := m[key]; ok {
		if b, ok := val.(bool); ok {
			return b, true
		}
	}
	return false, false
}

// GetInt safely extracts an integer value from a map
func (h *MapHelper) GetInt(m map[string]any, key string) (int, bool) {
	if val, ok := m[key]; ok {
		switch v := val.(type) {
		case int:
			return v, true
		case int64:
			return int(v), true
		case float64:
			return int(v), true
		}
	}
	return 0, false
}

// CopyMap creates a deep copy of a map
func (h *MapHelper) CopyMap(src map[string]any) map[string]any {
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// SyncMapToSlice converts a sync.Map to a slice of values
func (h *MapHelper) SyncMapToSlice(m *sync.Map) []any {
	result := make([]any, 0)
	m.Range(func(key, value any) bool {
		result = append(result, value)
		return true
	})
	return result
}

// SyncMapKeys returns all keys from a sync.Map
func (h *MapHelper) SyncMapKeys(m *sync.Map) []any {
	result := make([]any, 0)
	m.Range(func(key, value any) bool {
		result = append(result, key)
		return true
	})
	return result
}
