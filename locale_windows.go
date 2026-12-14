package main

import "golang.org/x/sys/windows"


// systemLanguages consulta el idioma de interfaz del usuario sin CGO ni procesos externos.
func systemLanguages() []string {
	proc := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")
	if err := proc.Find(); err != nil {
		return nil
	}
	id, _, _ := proc.Call()
	switch id & 0x3ff {
	case 0x09:
		return []string{"en"}
	case 0x0a:
		return []string{"es"}
	case 0x16:
		return []string{"pt-BR"}
	case 0x07:
		return []string{"de"}
	case 0x04:
		if id == 0x0804 || id == 0x1004 {
			return []string{"zh-Hans"}
		}
	}
	return nil
}
