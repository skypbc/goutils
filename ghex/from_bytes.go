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

func (fo *fromOptions) Upper(upper bool) *fromOptions {
	fo.opts = append(fo.opts, func(cfg *fromConfig) {
		cfg.Upper = upper
	})
	return fo
}

func (fo *fromOptions) Prefix(prefix string) *fromOptions {
	fo.opts = append(fo.opts, func(cfg *fromConfig) {
		cfg.Prefix = prefix
	})
	return fo
}

func (fo *fromOptions) Sep(sep string) *fromOptions {
	fo.opts = append(fo.opts, func(cfg *fromConfig) {
		cfg.Sep = sep
	})
	return fo
}

func (fo *fromOptions) RowSize(size int) *fromOptions {
	fo.opts = append(fo.opts, func(cfg *fromConfig) {
		cfg.RowSize = size
	})
	return fo
}

func (fo *fromOptions) Ident(ident string) *fromOptions {
	fo.opts = append(fo.opts, func(cfg *fromConfig) {
		cfg.Ident = ident
	})
	return fo
}

func (fo *fromOptions) IdentCount(identCount int) *fromOptions {
	fo.opts = append(fo.opts, func(cfg *fromConfig) {
		cfg.IdentCount = identCount
	})
	return fo
}

func (fo *fromOptions) IdentFromLine(identFromLine int) *fromOptions {
	fo.opts = append(fo.opts, func(cfg *fromConfig) {
		cfg.IdentStartFromLine = identFromLine
	})
	return fo
}

type fromConfig struct {
	Upper              bool
	Prefix             string
	Sep                string
	RowSize            int
	Ident              string
	IdentCount         int
	IdentStartFromLine int
}

func FromBytes(data []byte, opts ...*fromOptions) (res string) {
	n := len(data)
	if n == 0 {
		return ""
	}

	cfg := fromConfig{
		Ident: " ",
	}

	for _, opts_ := range opts {
		for _, opt := range opts_.opts {
			opt(&cfg)
		}
	}

	var sb strings.Builder
	var line int
	for i, b := range data {
		if i == 0 {
			if cfg.IdentCount > 0 && cfg.IdentStartFromLine == 0 {
				sb.WriteString(strings.Repeat(cfg.Ident, cfg.IdentCount))
			}
		}

		if i > 0 && cfg.Sep != "" {
			sb.WriteString(cfg.Sep)
			if cfg.RowSize > 0 && (i%cfg.RowSize) == 0 {
				sb.WriteString("\n")
				line++
				if cfg.IdentCount > 0 && line >= cfg.IdentStartFromLine {
					sb.WriteString(strings.Repeat(cfg.Ident, cfg.IdentCount))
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
