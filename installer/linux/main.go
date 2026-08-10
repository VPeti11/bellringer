package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const (
	ProgramName = "bellringer"
	AuthorName  = "VPeti"
	GitRepoURL  = "https://git.scariff.hu/vpeti/bellringer.git"
)

var lang = "en"
var branch = "main"

var translations = map[string]map[string]string{
	"en": {
		"welcome":     "Welcome to %s installer",
		"madeby":      "Made by %s",
		"press_enter": "Press Enter to continue...",
		"installing":  "Installing dependencies...",
		"cloning":     "Cloning repository...",
		"removing":    "Removing precompiled binary (if any)...",
		"building":    "Building bellringer...",
		"linking":     "Linking to /usr/bin...",
		"success":     "\nbellringer installed successfully!",
		"run":         "Run it with: bellringer",
		"ask_lang":    "Choose language (en/hu): ",
		"no_pm":       "No supported package manager found (apt/dnf/pacman)",
		"linux_only":  "This installer only supports Linux",
		"ask_branch": "Choose branch (main/dev): ",
	},
	"hu": {
		"welcome":     "Üdv a %s telepítőben",
		"madeby":      "Készítette: %s",
		"press_enter": "Nyomj Entert a folytatáshoz...",
		"installing":  "Függőségek telepítése...",
		"cloning":     "Repository klónozása...",
		"removing":    "Előre fordított bináris törlése (ha van)...",
		"building":    "bellringer buildelése...",
		"linking":     "Linkelés /usr/bin-be...",
		"success":     "\nbellringer sikeresen telepítve!",
		"run":         "Futtatás: bellringer",
		"ask_lang":    "Válassz nyelvet (en/hu): ",
		"no_pm":       "Nincs támogatott csomagkezelő (apt/dnf/pacman)",
		"linux_only":  "Ez a telepítő csak Linuxot támogat",
		"ask_branch": "Válassz branchet (main/dev): ",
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

	repoDir, err := BellringerDir()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(t("cloning"))
	if err := CloneRepo(repoDir); err != nil {
		log.Fatal(err)
	}

	fmt.Println(t("removing"))
	if err := RemoveExistingBinary(repoDir); err != nil {
		log.Fatal(err)
	}

	fmt.Println(t("building"))
	if err := BuildBinary(repoDir); err != nil {
		log.Fatal(err)
	}

	fmt.Println(t("linking"))
	if err := LinkBinary(repoDir); err != nil {
		log.Fatal(err)
	}
	CreateDesktopEntry()
	fmt.Println(t("success"))
	fmt.Println(t("run"))
}

func AskLanguage() {
	fmt.Print(translations["en"]["ask_lang"])
	input, _ := bufio.NewReader(os.Stdin).ReadString('\n')

	if input == "hu\n" {
		lang = "hu"
	}
}

func CheckLinux() {
	if runtime.GOOS != "linux" {
		log.Fatal(t("linux_only"))
	}
}

func BellringerDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".bellringer"), nil
}

func CloneRepo(dir string) error {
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

	script := fmt.Sprintf(`#!/bin/sh
	cd "%s" || exit 1
	exec "%s/bellringer"
	`, repoDir, repoDir)

	tmp := "/tmp/bellringer-launcher"

	if err := os.WriteFile(tmp, []byte(script), 0755); err != nil {
		return err
	}

	_ = exec.Command("sudo", "rm", "-f", dst).Run()

	cmd := exec.Command("sudo", "cp", tmp, dst)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func CreateDesktopEntry() error {
	repoDir, err := BellringerDir()
	if err != nil {
		log.Fatal(err)
	}

	content := fmt.Sprintf(`[Desktop Entry]
	Version=1.0
	Type=Application
	Name=Bellringer
	Comment=School Bell System
	Exec=/usr/bin/bellringer
	Icon=%s/br.ico
	Terminal=true
	Categories=Utility;Education;
	`, repoDir)

	tmp := "/tmp/bellringer.desktop"

	if err := os.WriteFile(tmp, []byte(content), 0644); err != nil {
		return err
	}

	cmd := exec.Command(
		"sudo",
		"cp",
		tmp,
		"/usr/share/applications/bellringer.desktop",
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func DetectPackageManager() string {
	switch {
	case CommandExists("apt"):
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
			_ = exec.Command("sudo", "apt", "update").Run()
			return exec.Command("sudo", "apt", "install", "-y", "git", "go", "libasound2-dev").Run()
		case "dnf":
			return exec.Command("sudo", "dnf", "install", "-y", "git", "go", "alsa-lib-devel").Run()
		case "pacman":
			return exec.Command("sudo", "pacman", "-Syu", "--noconfirm", "git", "go", "alsa-lib").Run()
	}
	return nil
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
	cmd.Run()
}

func AskBranch() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print(t("ask_branch"))

		input, _ := reader.ReadString('\n')

		switch input {
			case "main\n":
				branch = "main"
				return
			case "dev\n":
				branch = "dev"
				return
		}

		fmt.Println("Invalid branch. Use main or dev.")
	}
}
