package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	ProgramName = "bellringer"
	AuthorName  = "VPeti"
	GitRepoURL  = "https://git.scariff.hu/vpeti/bellringer.git"
	InstallDir  = "/bellringer"
	StartScript = "/start.sh"
)

var lang = "en"
var branch = "main"

var translations = map[string]map[string]string{
	"en": {
		"welcome":     "Welcome to %s installer",
		"madeby":      "Made by %s",
		"press_enter": "Press Enter to continue...",
		"installing":  "Installing dependencies...",
		"cloning":     "Cloning/updating repository in /bellringer...",
		"removing":    "Removing precompiled binary (if any)...",
		"building":    "Building bellringer...",
		"linking":     "Linking to /usr/bin...",
		"startscript": "Creating /start.sh...",
		"desktop":     "Creating desktop entry...",
		"success":     "\nbellringer installed successfully!",
		"run":         "Run it from terminal with: bellringer",
		"ask_lang":    "Choose language (en/hu): ",
		"no_pm":       "No supported package manager found (apt/dnf/pacman)",
		"linux_only":  "This installer only supports Linux",
		"ask_branch":  "Choose branch (main/dev): ",
	},
	"hu": {
		"welcome":     "Üdv a %s telepítőben",
		"madeby":      "Készítette: %s",
		"press_enter": "Nyomj Entert a folytatáshoz...",
		"installing":  "Függőségek telepítése...",
		"cloning":     "Repository klónozása/frissítése a /bellringer mappába...",
		"removing":    "Előre fordított bináris törlése (ha van)...",
		"building":    "bellringer buildelése...",
		"linking":     "Linkelés /usr/bin-be...",
		"startscript": "/start.sh létrehozása...",
		"desktop":     "Asztali indítóikon létrehozása...",
		"success":     "\nbellringer sikeresen telepítve!",
		"run":         "Futtatás terminálból: bellringer",
		"ask_lang":    "Válassz nyelvet (en/hu): ",
		"no_pm":       "Nincs támogatott csomagkezelő (apt/dnf/pacman)",
		"linux_only":  "Ez a telepítő csak Linuxot támogat",
		"ask_branch":  "Válassz branchet (main/dev): ",
	},
}

func t(key string) string {
	return translations[lang][key]
}

func main() {
	AskLanguage()
	CheckLinux()
	ShowWelcome()
	AskBranch()

	pm := DetectPackageManager()
	if pm == "" {
		log.Fatal(t("no_pm"))
	}

	fmt.Println(t("installing"))
	if err := InstallDependencies(pm); err != nil {
		log.Fatal(err)
	}

	fmt.Println(t("cloning"))
	if err := SetupAndCloneRepo(InstallDir); err != nil {
		log.Fatal(err)
	}

	fmt.Println(t("removing"))
	if err := RemoveExistingBinary(InstallDir); err != nil {
		log.Fatal(err)
	}

	fmt.Println(t("building"))
	if err := BuildBinary(InstallDir); err != nil {
		log.Fatal(err)
	}

	fmt.Println(t("linking"))
	if err := LinkBinary(InstallDir); err != nil {
		log.Fatal(err)
	}

	fmt.Println(t("startscript"))
	if err := CreateStartScript(InstallDir); err != nil {
		log.Fatal(err)
	}

	fmt.Println(t("desktop"))
	if err := CreateDesktopEntry(InstallDir); err != nil {
		log.Fatal(err)
	}

	_ = FinalizePermissions(InstallDir)

	fmt.Println(t("success"))
	fmt.Println(t("run"))
}

func AskLanguage() {
	fmt.Print(translations["en"]["ask_lang"])
	input, _ := bufio.NewReader(os.Stdin).ReadString('\n')

	if strings.TrimSpace(input) == "hu" {
		lang = "hu"
	}
}

func CheckLinux() {
	if runtime.GOOS != "linux" {
		log.Fatal(t("linux_only"))
	}
}

func SetupAndCloneRepo(dir string) error {
	if err := runSudo("mkdir", "-p", dir); err != nil {
		return err
	}

	if currUser, err := user.Current(); err == nil {
		_ = runSudo("chown", "-R", fmt.Sprintf("%s:%s", currUser.Username, currUser.Username), dir)
	}

	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		cmd := exec.Command("git", "pull", "--force", "origin", branch)
		cmd.Dir = dir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}

	cmd := exec.Command(
		"git",
		"clone",
		"--depth", "1",
		"--branch", branch,
		GitRepoURL,
		dir,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func RemoveExistingBinary(repoDir string) error {
	bin := filepath.Join(repoDir, ProgramName)
	if _, err := os.Stat(bin); err == nil {
		return os.Remove(bin)
	}
	return nil
}

func BuildBinary(repoDir string) error {
	cmd := exec.Command("go", "build", "-o", ProgramName)
	cmd.Dir = repoDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func LinkBinary(repoDir string) error {
	dst := "/usr/bin/bellringer"

	script := fmt.Sprintf("#!/bin/sh\ncd \"%s\" || exit 1\nexec \"%s/bellringer\" \"$@\"\n", repoDir, repoDir)

	tmp := "/tmp/bellringer-launcher"
	if err := os.WriteFile(tmp, []byte(script), 0755); err != nil {
		return err
	}

	_ = runSudo("rm", "-f", dst)
	if err := runSudo("cp", tmp, dst); err != nil {
		return err
	}
	return runSudo("chmod", "+x", dst)
}

func CreateStartScript(repoDir string) error {
	script := fmt.Sprintf("#!/bin/bash\ncd %s || exit 1\nsudo rm -f log.txt\nsudo ./bellringer || true\n", repoDir)

	tmp := "/tmp/bellringer-start.sh"
	if err := os.WriteFile(tmp, []byte(script), 0755); err != nil {
		return err
	}

	_ = runSudo("rm", "-f", StartScript)
	if err := runSudo("cp", tmp, StartScript); err != nil {
		return err
	}
	return runSudo("chmod", "+x", StartScript)
}

func CreateDesktopEntry(repoDir string) error {
	execCmd := fmt.Sprintf(`sh -c "qterminal -e %s & sleep 2; xdotool search --onlyvisible --class qterminal | head -n 1 | xargs -r xdotool windowactivate --sync; xdotool search --onlyvisible --class qterminal | head -n 1 | xargs -r xdotool windowsize 100%% 100%%; wmctrl -r :ACTIVE: -b add,maximized_vert,maximized_horz"`, StartScript)

	content := fmt.Sprintf("[Desktop Entry]\nVersion=1.0\nType=Application\nName=Bellringer\nComment=School Bell System\nExec=%s\nIcon=%s/br.ico\nTerminal=false\nCategories=Utility;Education;\n", execCmd, repoDir)

	tmp := "/tmp/bellringer.desktop"
	if err := os.WriteFile(tmp, []byte(content), 0644); err != nil {
		return err
	}

	return runSudo("cp", tmp, "/usr/share/applications/bellringer.desktop")
}

func FinalizePermissions(repoDir string) error {
	_ = runSudo("chmod", "-R", "777", repoDir)
	_ = runSudo("chmod", "+x", filepath.Join(repoDir, ProgramName))
	return nil
}

func DetectPackageManager() string {
	switch {
		case CommandExists("apt-get"):
			return "apt"
		case CommandExists("dnf"):
			return "dnf"
		case CommandExists("pacman"):
			return "pacman"
		default:
			return ""
	}
}

func CommandExists(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

func InstallDependencies(pm string) error {
	switch pm {
		case "apt":
			_ = runSudo("apt-get", "update")
			return runSudo("apt-get", "install", "-y", "git", "golang", "libasound2-dev", "x11-xserver-utils", "wmctrl", "xdotool", "qterminal")
		case "dnf":
			return runSudo("dnf", "install", "-y", "git", "golang", "alsa-lib-devel", "xset", "wmctrl", "xdotool", "qterminal")
		case "pacman":
			return runSudo("pacman", "-Syu", "--noconfirm", "git", "go", "alsa-lib", "xorg-xset", "wmctrl", "xdotool", "qterminal")
	}
	return nil
}

func runSudo(args ...string) error {
	cmd := exec.Command("sudo", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func ShowWelcome() {
	clear()
	fmt.Printf(t("welcome")+"\n", ProgramName)
	fmt.Printf(t("madeby")+"\n\n", AuthorName)
	fmt.Print(t("press_enter"))
	bufio.NewReader(os.Stdin).ReadBytes('\n')
	clear()
}

func clear() {
	cmd := exec.Command("clear")
	cmd.Stdout = os.Stdout
	_ = cmd.Run()
}

func AskBranch() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print(t("ask_branch"))
		input, _ := reader.ReadString('\n')

		switch strings.TrimSpace(input) {
			case "main":
				branch = "main"
				return
			case "dev":
				branch = "dev"
				return
		}

		fmt.Println("Invalid branch. Use main or dev.")
	}
}
