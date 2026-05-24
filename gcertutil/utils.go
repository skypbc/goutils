package gcertutil

import (
	"bytes"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"regexp"
	"strings"
)

var pemBlockRe = regexp.MustCompile(`(?s)-----BEGIN ([^-]+)-----(.*?)-----END ([^-]+)-----`)

func NormalizePEMString(data string) (string, error) {
	normalized, err := NormalizePEM([]byte(data))
	if err != nil {
		return "", err
	}
	return string(normalized), nil
}

func NormalizePEM(data []byte) ([]byte, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil, fmt.Errorf("empty PEM data")
	}

	matches := pemBlockRe.FindAllSubmatch(data, -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("PEM block not found")
	}

	var out bytes.Buffer

	for _, match := range matches {
		beginType := strings.TrimSpace(string(match[1]))
		endType := strings.TrimSpace(string(match[3]))

		if beginType != endType {
			return nil, fmt.Errorf("PEM block type mismatch: BEGIN %q, END %q", beginType, endType)
		}

		body := removePEMWhitespace(match[2])

		der, err := base64.StdEncoding.DecodeString(string(body))
		if err != nil {
			return nil, fmt.Errorf("invalid base64 data in PEM block %q: %w", beginType, err)
		}

		if err := pem.Encode(&out, &pem.Block{
			Type:  beginType,
			Bytes: der,
		}); err != nil {
			return nil, fmt.Errorf("failed to encode PEM block %q: %w", beginType, err)
		}
	}

	return out.Bytes(), nil
}

func removePEMWhitespace(data []byte) []byte {
	out := make([]byte, 0, len(data))

	for _, b := range data {
		switch b {
		case ' ', '\t', '\r', '\n':
			continue
		default:
			out = append(out, b)
		}
	}

	return out
}
