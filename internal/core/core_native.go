//go:build !js

package core

import (
	"fmt"
	"strings"

	core_5 "github.com/aethiopicuschan/cubism-go/internal/core/core_5"
	core_6 "github.com/aethiopicuschan/cubism-go/internal/core/core_6"
	"github.com/aethiopicuschan/cubism-go/internal/core/minimum"
)

func NewCore(lib string) (c Core, err error) {
	l, err := openLibrary(lib)
	if err != nil {
		return
	}
	mc, err := minimum.NewCore(l)
	if err != nil {
		return
	}
	version := mc.GetVersion()
	switch {
	case strings.HasPrefix(version, "5."):
		c, err = core_5.NewCore(l)
		return
	case strings.HasPrefix(version, "6."):
		c, err = core_6.NewCore(l)
		return
	}
	err = fmt.Errorf("unsupported version: %s", version)
	return
}
