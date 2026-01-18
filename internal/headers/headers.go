package headers

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
)

const separator = "\r\n"

type Headers struct {
	headers map[string]string
}

func (h *Headers) ForEach(f func(string, string)) {
	for key, value := range h.headers {
		f(key, value)
	}
}

// Returns the value of a field name
func (h Headers) Get(key string) string {
	return h.headers[strings.ToLower(key)]
}

// Sets a value for a field name that is not yet set; if the field name exists, the value is appended to the existing value
func (h *Headers) Set(key, value string) {
	lowkey := strings.ToLower(key)
	if _, ok := h.headers[lowkey]; ok {
		h.headers[lowkey] += ", " + value
	} else {
		h.headers[lowkey] = value
	}
}

// Instead of appending to the value, sets a value from scratch
func (h *Headers) Replace(key, value string) {
	h.headers[strings.ToLower(key)] = value
}

func (h *Headers) Delete(key string) {
	delete(h.headers, strings.ToLower(key))
}

func (h Headers) ToString() (result string) {
	for key, value := range h.headers {
		result += fmt.Sprintf("- %s: %s\n", key, value)
	}
	return
}

func NewHeaders() *Headers {
	return &Headers{
		headers: make(map[string]string),
	}
}

func (h *Headers) Parse(data []byte) (int, bool, error) {
	allowedSpecialCharacters := []rune{'!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~'}
	endline := 0
	readBytes := 0
	var line string
	for {
		if bytes.Equal(data, []byte(separator)) {
			return readBytes + len(separator), true, nil
		}
		endline = bytes.Index(data, []byte(separator))
		if endline == -1 {
			return 0, false, nil
		}

		line = string(data[:endline])
		_key, _value, ok := strings.Cut(line, ":")
		if !ok {
			return 0, false, fmt.Errorf("Malformed header line: %s", line)
		}
		if _value == "" {
			return 0, false, fmt.Errorf("Missing field value")
		}
		if strings.HasSuffix(_key, " ") {
			return 0, false, fmt.Errorf("Unexpected space after field name.")
		}

		key := strings.TrimSpace(_key)
		for _, char := range key {
			if !slices.Contains(allowedSpecialCharacters, char) && !('0' <= char && char <= '9') && !('a' <= char && char <= 'z') && !('A' <= char && char <= 'Z') {
				return 0, false, fmt.Errorf("Invalid character %c in the field name %s", char, key)
			}
		}
		value := strings.TrimSpace(_value)
		h.Set(key, value)

		// end of loop
		readBytes += endline + len(separator)
		data = data[endline+len(separator):]
	}
}

func (h *Headers) ParseSingle(data []byte) (int, bool, error) {
	allowedSpecialCharacters := []rune{'!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~'}
	if bytes.HasPrefix(data, []byte(separator)) {
		return len(separator), true, nil
	}
	endline := bytes.Index(data, []byte(separator))
	if endline == -1 {
		return 0, false, nil
	}

	line := string(data[:endline])
	_key, _value, ok := strings.Cut(line, ":")
	if !ok {
		return 0, false, fmt.Errorf("Malformed header line: %s", line)
	}
	if _value == "" {
		return 0, false, fmt.Errorf("Missing field value")
	}
	if strings.HasSuffix(_key, " ") {
		return 0, false, fmt.Errorf("Unexpected space after field name.")
	}

	key := strings.TrimSpace(_key)
	for _, char := range key {
		if !slices.Contains(allowedSpecialCharacters, char) && !('0' <= char && char <= '9') && !('a' <= char && char <= 'z') && !('A' <= char && char <= 'Z') {
			return 0, false, fmt.Errorf("Invalid character %c in the field name %s", char, key)
		}
	}
	value := strings.TrimSpace(_value)
	h.Set(key, value)

	readBytes := endline + len(separator)
	return readBytes, false, nil
}
