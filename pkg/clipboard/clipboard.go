package clipboard

import (
	"github.com/atotto/clipboard"
)

// ReadAll reads text from the clipboard
func ReadAll() (string, error) {
	return clipboard.ReadAll()
}

// WriteAll writes text to the clipboard (useful for testing)
func WriteAll(text string) error {
	return clipboard.WriteAll(text)
}
