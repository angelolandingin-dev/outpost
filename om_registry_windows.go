//go:build windows

package main

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

func readOutputMessengerSetting(name string) string {
	if strings.TrimSpace(name) == "" {
		return ""
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, `SOFTWARE\vb and vba program settings\OutputMessenger\Settings`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue(name)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(v)
}
