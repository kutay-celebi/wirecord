//go:build !windows

package i18n

func Detect() Lang {
	return English
}
