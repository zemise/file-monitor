package server

import (
	"os/exec"
	"strings"
)

func openFileDialog() string {
	cmd := exec.Command("osascript", "-e",
		`POSIX path of (choose file with prompt "选择要监控的文件:")`)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func openFilesDialog() []string {
	cmd := exec.Command("osascript", "-e",
		`set filesChosen to choose file with prompt "选择要监控的文件（可多选）:" with multiple selections allowed
set paths to {}
repeat with f in filesChosen
	set end of paths to POSIX path of f
end repeat
set AppleScript's text item delimiters to "\n"
return paths as string`)
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	s := strings.TrimSpace(string(out))
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func openFolderDialog() string {
	cmd := exec.Command("osascript", "-e",
		`POSIX path of (choose folder with prompt "选择目标文件夹:")`)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
