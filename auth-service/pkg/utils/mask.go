package utils

import (
	"encoding/json"
	"regexp"
	"strings"
)

var SensitiveFields = []string{
	"password",
	"token",
	"refresh_token",
	"access_token",
	"secret",
	"api_key",
	"apikey",
	"authorization",
	"credential",
	"private_key",
	"privatekey",
}

func MaskSensitiveData(data string) string {
	if data == "" || len(data) > 50000 {
		return data
	}

	var jsonData map[string]interface{}
	if err := json.Unmarshal([]byte(data), &jsonData); err == nil {
		masked := maskJSONFields(jsonData)
		if result, err := json.Marshal(masked); err == nil {
			return string(result)
		}
	}

	result := data
	for _, field := range SensitiveFields {
		pattern := regexp.MustCompile(`"` + field + `"\s*:\s*"[^"]*"`)
		result = pattern.ReplaceAllString(result, `"`+field+`":"***MASKED***"`)

		pattern = regexp.MustCompile(field + `=[^\s&]*`)
		result = pattern.ReplaceAllString(result, field+`=***MASKED***`)
	}

	authPattern := regexp.MustCompile(`Bearer\s+[A-Za-z0-9\-._~+/]+=*`)
	result = authPattern.ReplaceAllString(result, "Bearer ***MASKED***")

	return result
}

func maskJSONFields(data map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	for key, value := range data {
		lowerKey := strings.ToLower(key)

		isSensitive := false
		for _, field := range SensitiveFields {
			if strings.Contains(lowerKey, field) {
				isSensitive = true
				break
			}
		}

		if isSensitive {
			result[key] = "***MASKED***"
		} else {
			switch v := value.(type) {
			case map[string]interface{}:
				result[key] = maskJSONFields(v)
			case []interface{}:
				result[key] = maskJSONArray(v)
			default:
				result[key] = value
			}
		}
	}

	return result
}

func maskJSONArray(data []interface{}) []interface{} {
	result := make([]interface{}, len(data))

	for i, item := range data {
		switch v := item.(type) {
		case map[string]interface{}:
			result[i] = maskJSONFields(v)
		case []interface{}:
			result[i] = maskJSONArray(v)
		default:
			result[i] = item
		}
	}

	return result
}
