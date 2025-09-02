package envhelper

import (
	"fmt"
	"os"
	"strings"
)

// Tries to get the value from an environment variable directly.
// If not found, tries key_FILE containing a path to a file.
// Returns trimmed file contents if found.
func GetOrReadFile(key string) (string, error) {
	if value, ok := os.LookupEnv(key); ok {
		return value, nil
	}

	filePathKey := key + "_FILE"
	if filePath, ok := os.LookupEnv(filePathKey); ok {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return "", err
		}
		return strings.Trim(string(data), "\r\n"), nil
	}

	return "", fmt.Errorf("neither '%s' nor '%s' environment variables are present", key, filePathKey)
}

// Calls GetOrReadFile(key). Panics on error.
func GetOrPanic(key string) string {
	value, err := GetOrReadFile(key)
	if err != nil {
		panic(err)
	}
	return value
}

// Calls GetOrReadFile(key). Returns defaultValue on error.
func GetOrDefault(key, defaultValue string) string {
	value, err := GetOrReadFile(key)
	if err != nil {
		return defaultValue
	}
	return value
}
