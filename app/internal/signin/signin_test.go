package signin

import "testing"

func TestTheProgramARunEntryStarts(t *testing.T) {
	for line, want := range map[string]string{
		`"C:\Users\h\AppData\Local\Programs\BRUV 2\bruv.exe" --tray`: `C:\Users\h\AppData\Local\Programs\BRUV 2\bruv.exe`,
		`C:\BRUV\bruv.exe --tray`:                                    `C:\BRUV\bruv.exe`,
		`  C:\BRUV\bruv.exe`:                                         `C:\BRUV\bruv.exe`,
		`"unclosed`:                                                  `unclosed`,
	} {
		if got := programOf(line); got != want {
			t.Errorf("programOf(%q) = %q, want %q", line, got, want)
		}
	}
}
