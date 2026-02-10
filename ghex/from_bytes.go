package ghex

import (
	"fmt"
	"strings"
)

func NewFromBytesOptions() *fromOptions {
	return &fromOptions{}
}

type fromOptions struct {
	opts []func(*fromConfig)
}

func (fo *fromOptions) WithUpper(upper bool) *fromOptions {
	fo.opts = append(fo.opts, func(cfg *fromConfig) {
		cfg.Upper = upper
	})
	return fo
}

func (fo *fromOptions) WithPrefix(prefix string) *fromOptions {
	fo.opts = append(fo.opts, func(cfg *fromConfig) {
		cfg.Prefix = prefix
	})
	return fo
}

func (fo *fromOptions) WithSep(sep string) *fromOptions {
	fo.opts = append(fo.opts, func(cfg *fromConfig) {
		cfg.Sep = sep
	})
	return fo
}

func (fo *fromOptions) WithSize(size int) *fromOptions {
	fo.opts = append(fo.opts, func(cfg *fromConfig) {
		cfg.Size = size
	})
	return fo
}

func (fo *fromOptions) WithIdentSize(identSize int) *fromOptions {
	fo.opts = append(fo.opts, func(cfg *fromConfig) {
		cfg.IdentSize = identSize
	})
	return fo
}

func (fo *fromOptions) WithIdentFromLine(identFromLine int) *fromOptions {
	fo.opts = append(fo.opts, func(cfg *fromConfig) {
		cfg.IdentFromLine = identFromLine
	})
	return fo
}

type fromConfig struct {
	Upper         bool
	Prefix        string
	Sep           string
	Size          int
	IdentSize     int
	IdentFromLine int
}

func FromBytes(data []byte, opts ...*fromOptions) (res string) {
	cfg := fromConfig{
		Upper:  false,
		Prefix: "",
		Sep:    "",
		Size:   0,
	}

	for _, opts_ := range opts {
		for _, opt := range opts_.opts {
			opt(&cfg)
		}
	}

	n := len(data)
	if n == 0 {
		return ""
	}

	var sb strings.Builder
	var line int
	for i, b := range data {
		if i == 0 {
			if cfg.IdentSize > 0 && cfg.IdentFromLine == 0 {
				sb.WriteString(strings.Repeat(" ", cfg.IdentSize))
			}
		}

		if i > 0 && cfg.Sep != "" {
			sb.WriteString(cfg.Sep)
			if cfg.Size > 0 && (i%cfg.Size) == 0 {
				sb.WriteString("\n")
				line++
				if cfg.IdentSize > 0 && line >= cfg.IdentFromLine {
					sb.WriteString(strings.Repeat(" ", cfg.IdentSize))
				}
			}
		}

		if cfg.Prefix != "" {
			sb.WriteString(cfg.Prefix)
		}

		if cfg.Upper {
			sb.WriteString(fmt.Sprintf("%02X", b))
		} else {
			sb.WriteString(fmt.Sprintf("%02x", b))
		}
	}

	return sb.String()
}
