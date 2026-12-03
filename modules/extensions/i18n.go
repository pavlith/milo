package extensions

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func loadDictionaries(manifest *protocol.Manifest, read func(string) ([]byte, error)) error {
	if len(manifest.Localization) == 0 {
		return nil
	}
	if manifest.Localization["en"] == "" {
		return fmt.Errorf("localization requires an English dictionary")
	}
	dictionaries := make(protocol.Dictionaries, len(manifest.Localization))
	for locale, name := range manifest.Localization {
		if (locale != "en" && locale != "ru") || !packagePath(name) || path.Ext(name) != ".json" {
			return fmt.Errorf("invalid localization entry for %s", locale)
		}
		data, err := read(name)
		if err != nil {
			return err
		}
		if len(data) > maxManifest {
			return fmt.Errorf("dictionary exceeds the manifest size limit: %s", name)
		}
		dictionary, err := protocol.DecodeDictionary(data)
		if err != nil {
			return fmt.Errorf("invalid dictionary %s: %w", name, err)
		}
		dictionaries[locale] = dictionary
	}
	for key := range dictionaries["ru"] {
		if _, exists := dictionaries["en"][key]; !exists {
			return fmt.Errorf("translation is missing from English: %s", key)
		}
	}
	manifest.Dictionaries = dictionaries
	return nil
}

func readPackageDictionary(root *os.Root, name string) ([]byte, error) {
	for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
		info, err := root.Lstat(dir)
		if err != nil || !info.IsDir() {
			return nil, fmt.Errorf("invalid dictionary directory: %s", dir)
		}
	}
	return readBounded(root, name, maxManifest)
}

func validateTranslation(m protocol.Manifest, key string, limit int) error {
	if key == "" {
		return nil
	}
	if english := m.Dictionaries["en"][key]; strings.TrimSpace(english) == "" || len(english) > limit {
		return fmt.Errorf("invalid English metadata translation: %s", key)
	}
	if len(m.Dictionaries["ru"][key]) > limit {
		return fmt.Errorf("invalid Russian metadata translation: %s", key)
	}
	return nil
}

func readBundledDictionaries(manifest *protocol.Manifest, files fs.FS) error {
	return loadDictionaries(manifest, func(name string) ([]byte, error) {
		if files == nil {
			return nil, fmt.Errorf("missing bundled dictionary: %s", name)
		}
		return fs.ReadFile(files, name)
	})
}

// metadataText preserves the supplied literal when there is no translation
// key and falls back to English when a package omits the Russian value.
func metadataText(m protocol.Manifest, key, fallback string) (string, string) {
	en, ru := m.Dictionaries["en"][key], m.Dictionaries["ru"][key]
	if en == "" {
		en = fallback
	}
	if ru == "" {
		ru = en
	}
	return en, ru
}

var messageParameter = regexp.MustCompile(`\{([0-9]+)\}`)

func messageText(m protocol.Manifest, ref *protocol.MessageRef, fallback string, limit int) (string, string, bool) {
	if ref == nil {
		return fallback, "", len(fallback) <= limit
	}
	if m.Dictionaries["en"][ref.Key] == "" || len(ref.Args) > 8 {
		return "", "", false
	}
	for _, arg := range ref.Args {
		if len(arg) > limit {
			return "", "", false
		}
	}
	en, ru := metadataText(m, ref.Key, fallback)
	ok := true
	replace := func(token string) string {
		index, err := strconv.Atoi(token[1 : len(token)-1])
		if err != nil || index >= len(ref.Args) {
			ok = false
			return token
		}
		return ref.Args[index]
	}
	en = messageParameter.ReplaceAllStringFunc(en, replace)
	ru = messageParameter.ReplaceAllStringFunc(ru, replace)
	return en, ru, ok && len(en) <= limit && len(ru) <= limit
}
