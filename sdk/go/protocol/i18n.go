package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

type Dictionaries map[string]map[string]string

var translationKey = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9._-]{0,127}$`)

// DecodeDictionary accepts an object with unique keys and string values.
func DecodeDictionary(data []byte) (map[string]string, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("dictionary must be UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if start, err := decoder.Token(); err != nil || start != json.Delim('{') {
		return nil, errors.New("dictionary must be a JSON object")
	}
	dictionary := make(map[string]string)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key, ok := token.(string)
		if !ok || !translationKey.MatchString(key) {
			return nil, errors.New("invalid translation key")
		}
		if _, exists := dictionary[key]; exists {
			return nil, fmt.Errorf("duplicate translation key: %s", key)
		}
		var value *string
		if err := decoder.Decode(&value); err != nil || value == nil || strings.TrimSpace(*value) == "" {
			return nil, fmt.Errorf("invalid translation: %s", key)
		}
		dictionary[key] = *value
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected trailing dictionary JSON")
	}
	return dictionary, nil
}
