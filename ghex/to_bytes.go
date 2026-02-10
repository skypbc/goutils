package ghex

import (
	"encoding/hex"
	"github.com/skypbc/goutils/gerrors"
	"strings"
)

func ToBytes(data string, sep ...string) (res []byte) {
	res, err := TryToBytes(data, sep...)
	if err != nil {
		panic(err)
	}
	return res
}

func TryToBytes(data string, sep ...string) (res []byte, err error) {
	if len(sep) > 0 {
		data = strings.ReplaceAll(data, sep[0], "")
	}
	if len(data)%2 != 0 {
		return nil, gerrors.NewIncorrectParamsError().
			SetTemplate(`hex string must be even, got length "{length}"`).
			AddInt("length", len(data))
	}
	bytes, err := hex.DecodeString(data)
	if err != nil {
		return nil, gerrors.Wrap(err)
	}
	return bytes, nil
}
