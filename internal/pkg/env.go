package pkg

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// LoadEnvFile parses a dotenv-formatted file and exports any variables that
// are not already present in the environment.
func LoadEnvFile(path string) error {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(line[len("export "):])
		}

		equals := strings.IndexRune(line, '=')
		if equals == -1 {
			return fmt.Errorf("malformed entry at line %d: missing '='", lineNumber)
		}

		key := strings.TrimSpace(line[:equals])
		if key == "" {
			return fmt.Errorf("malformed entry at line %d: empty key", lineNumber)
		}

		value := strings.TrimSpace(line[equals+1:])
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}

		// Avoid overriding variables that are already set externally.
		if _, present := os.LookupEnv(key); present {
			continue
		}

		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("set %q: %w", key, err)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}

	return nil
}

// LoadEnv retrieves an environment variable by key and converts it into the
// requested type, falling back to the provided default when the key is
// unset. Supported destination types include strings, booleans, signed and
// unsigned integers, floats, and time.Duration (along with their aliases).
func LoadEnv[T any](key string, defaultValue T) T {
	raw, exists := os.LookupEnv(key)
	if !exists {
		return defaultValue
	}

	value, err := parseEnvValue[T](raw)
	if err != nil {
		return defaultValue
	}

	return value
}

func parseEnvValue[T any](raw string) (T, error) {
	var zero T
	var target T

	targetType := reflect.TypeOf(target)
	if targetType == nil {
		return zero, fmt.Errorf("unsupported nil type")
	}

	if targetType == reflect.TypeOf(time.Duration(0)) {
		parsed, err := time.ParseDuration(raw)
		if err != nil {
			return zero, err
		}
		return any(parsed).(T), nil
	}

	switch targetType.Kind() {
	case reflect.String:
		return any(raw).(T), nil
	case reflect.Bool:
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return zero, err
		}
		return any(parsed).(T), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		parsed, err := strconv.ParseInt(raw, 10, targetType.Bits())
		if err != nil {
			return zero, err
		}
		holder := reflect.New(targetType).Elem()
		holder.SetInt(parsed)
		return holder.Interface().(T), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		parsed, err := strconv.ParseUint(raw, 10, targetType.Bits())
		if err != nil {
			return zero, err
		}
		holder := reflect.New(targetType).Elem()
		holder.SetUint(parsed)
		return holder.Interface().(T), nil
	case reflect.Float32, reflect.Float64:
		parsed, err := strconv.ParseFloat(raw, targetType.Bits())
		if err != nil {
			return zero, err
		}
		holder := reflect.New(targetType).Elem()
		holder.SetFloat(parsed)
		return holder.Interface().(T), nil
	default:
		return zero, fmt.Errorf("unsupported target type %s", targetType)
	}
}
