package i18n

import "golang.org/x/sys/windows"

func Detect() Lang {
	names, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil || len(names) == 0 {
		return English
	}
	return Match(names[0])
}
