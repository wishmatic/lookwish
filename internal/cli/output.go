package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
)

func WriteJSON(w io.Writer, value any) error {
	text, err := JSONString(value)
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintln(w, text); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}

	return nil
}

func JSONString(value any) (string, error) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode JSON: %w", err)
	}

	return string(data), nil
}

func FormatUSD(amount float64) string {
	return "$" + strconv.FormatFloat(amount, 'f', -1, 64)
}
