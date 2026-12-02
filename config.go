package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.bug.st/serial/enumerator"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

func configurate() {
	if configExists() {
		loadAllConfig()
		return
	}

	reader := bufio.NewReader(os.Stdin)

	selectLanguage(reader)
	askSerialPort(reader)
	fmt.Print(tr(
		"1 = true, 2 = false",
		"1 = igen, 2 = nem",
	))
	configureWeb(reader)
	askShortTimes(reader)
	askRingTime(reader)

	saveAllConfig()
	loadAllConfig()
	clearScreen()
}

func configExists() bool {
	_, err := os.Stat(configPath)
	return err == nil
}

func selectLanguage(reader *bufio.Reader) {
	fmt.Println("Select language / Válassz nyelvet:")
	fmt.Println("1. English")
	fmt.Println("2. Magyar")
	fmt.Print("Choice/Választás (1/2): ")

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	useEnglish = (input == "1")
}

func configureWeb(reader *bufio.Reader) {
	webEnabled = askBool(reader,
		tr("\nEnable web server? (1/2) [1]: ",
			"\nEngedélyezze a web szervert? (1/2) [1]: "),
		true,
	)

	webPort = askString(reader,
		tr("Web server port [8074]: ", "Port a web szerverhez [8074]: "),
		"8074",
	)

	createUser := func(defUser string, role Role, defPass string) {
		username := askString(reader,
			tr("Username ["+defUser+"]: ",
				"Felhasználónév ["+defUser+"]: "),
			defUser,
		)

		passwordHash := askPassword(reader,
			tr("Password ["+defPass+"]: ",
				"Jelszó ["+defPass+"]: "),
			defPass,
		)

		webUsers = append(webUsers, WebUser{
			Username:     username,
			PasswordHash: passwordHash,
			Role:         role,
		})
	}

	createUser("admin", RoleAdmin, "admin123")

	addExtras := askBool(reader,
		tr("\nAdd default viewer and operator users? (1/2) [2]: ",
			"\nHozzáadja a néző és operátor felhasználókat? (1/2) [2]: "),
		false,
	)

	if addExtras {
		createUser("viewer", RoleViewer, "viewer123")
		createUser("operator", RoleOperator, "operator123")
	}

	webLocalOnly = askBool(reader,
		tr("\nBind web server to localhost only? (1=127.0.0.1 / 2=0.0.0.0) [1]: ",
			"\nA web szerver csak localhoston fusson? (1=127.0.0.1 / 2=0.0.0.0) [1]: "),
		true,
	)

}

func askShortTimes(reader *bufio.Reader) {
	fmt.Print(tr(
		"\nDo you want to add short times? (1/2): ",
		"\nAkarsz rövid időket hozzáadni? (1/2): ",
	))

	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(strings.ToLower(choice))

	if choice != "1" {
		return
	}

	fmt.Print(tr(
		"Enter times (HH:MM:SS, separated by comma): ",
		"Adj meg időket (HH:MM:SS, vesszővel elválasztva): ",
	))

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input == "" {
		return
	}

	times := strings.Split(input, ",")

	shortTimesMu.Lock()
	defer shortTimesMu.Unlock()

	for _, t := range times {
		t = strings.TrimSpace(t)

		if _, err := time.Parse("15:04:05", t); err != nil {
			addLog(tr("Invalid time: ", "Hibás idő: ") + t)
			continue
		}

		shortTimes[t] = true
	}
}

func askSerialPort(reader *bufio.Reader) {
	ports, err := enumerator.GetDetailedPortsList()
	if err != nil || len(ports) == 0 {
		addLog(tr("No serial ports found. Serial disabled.", "Nem található soros port. Soros kapcsolat kikapcsolva."))
		noserial = true
		return
	}

	fmt.Println(tr("\nAvailable serial ports:", "\nElérhető soros portok:"))
	for i, port := range ports {
		fmt.Printf("[%d] %s", i, port.Name)
		if port.IsUSB {
			fmt.Printf(" (USB VID: %s PID: %s)", port.VID, port.PID)
		}
		fmt.Println()
	}

	fmt.Print(tr("Select port number (or type 'no'): ", "Válasszon port számot (vagy írjon 'no'-t): "))
	valasz, _ := reader.ReadString('\n')
	valasz = strings.TrimSpace(strings.ToLower(valasz))

	if valasz == "no" || valasz == "" {
		noserial = true
		KivalasztottPort = ""
		return
	}

	var index int
	_, err = fmt.Sscanf(valasz, "%d", &index)
	if err != nil || index < 0 || index >= len(ports) {
		fmt.Println(tr("Invalid selection, disabling serial.", "Érvénytelen választás, soros port kikapcsolva."))
		noserial = true
		KivalasztottPort = "no"
	} else {
		KivalasztottPort = ports[index].Name
		noserial = false
		fmt.Println(tr("Selected: ", "Kiválasztva: "), KivalasztottPort)
	}
}

func askRingTime(reader *bufio.Reader) {
	input := askString(reader,
		tr("\nRing time in seconds [8]: ",
			"\nCsengési idő másodpercben [8]: "),
		"8",
	)

	sec, err := time.ParseDuration(input + "s")
	if err != nil || sec <= 0 {
		ringTime = 8 * time.Second
		return
	}

	ringTime = sec
}

func askString(reader *bufio.Reader, prompt, def string) string {
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input == "" {
		return def
	}
	return input
}

func askBool(reader *bufio.Reader, prompt string, def bool) bool {
	fmt.Print(prompt)

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input == "" {
		return def
	}

	switch input {
	case "1":
		return true
	case "2":
		return false
	default:
		return def
	}
}

func askPassword(_ *bufio.Reader, prompt, def string) string {
	fmt.Print(prompt)

	bytePassword, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()

	password := def
	if err == nil && len(bytePassword) > 0 {
		password = strings.TrimSpace(string(bytePassword))
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash)
}

func loadAllConfig() {
	webUsers = nil
	data, err := os.ReadFile(configPath)
	if err != nil {
		return
	}

	toggleMu.Lock()
	toggleQueue = nil
	toggleMu.Unlock()

	lines := strings.Split(string(data), "\n")

	newShortTimes := map[string]bool{}
	audioSchedulesMu.Lock()
	audioSchedules = map[string]string{}
	audioSchedulesMu.Unlock()

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key, value := parts[0], parts[1]

		switch key {
		case "eng":
			useEnglish = (value == "1")

		case "ring_time":
			sec, err := time.ParseDuration(value + "s")
			if err == nil && sec > 0 {
				ringTime = sec
			}

		case "serial_port":
			KivalasztottPort = value
			noserial = (value == "no")

		case "web_enabled":
			webEnabled = (value == "true")

		case "web_port":
			webPort = value

		case "web_local_only":
			webLocalOnly = (value == "true")

		case "web_user":
			parts := strings.Split(value, "|")

			if len(parts) != 3 {
				continue
			}

			webUsers = append(webUsers, WebUser{
				Username:     parts[0],
				PasswordHash: parts[1],
				Role:         Role(parts[2]),
			})

		case "short":
			if value != "" {
				newShortTimes[value] = true
			}

		case "audio":
			parts := strings.SplitN(value, "|", 2)
			if len(parts) == 2 {
				cleanName := filepath.Clean(parts[1])
				if _, err := time.Parse("15:04:05", parts[0]); err == nil && strings.HasPrefix(cleanName, "sounds"+string(os.PathSeparator)) && strings.ToLower(filepath.Ext(cleanName)) == ".mp3" {
					audioSchedulesMu.Lock()
					audioSchedules[parts[0]] = cleanName
					audioSchedulesMu.Unlock()
				}
			}

		case "scheduled":
			parts := strings.Split(value, ",")
			if len(parts) != 2 {
				continue
			}

			dt := parts[0]
			st := parts[1]

			parsedTime, err := time.ParseInLocation("060102 150405", dt, time.Local)
			if err != nil {
				continue
			}

			state := st == "1"

			toggleMu.Lock()
			toggleQueue = append(toggleQueue, ScheduledToggle{
				Time:  parsedTime,
				State: state,
			})
			toggleMu.Unlock()
		}
	}

	shortTimesMu.Lock()
	shortTimes = newShortTimes
	shortTimesMu.Unlock()
}

func saveAllConfig() {
	var engVal string
	if useEnglish {
		engVal = "1"
	} else {
		engVal = "0"
	}

	content := fmt.Sprintf(
		"eng=%s\nserial_port=%s\nweb_enabled=%t\nweb_port=%s\nring_time=%d\nweb_local_only=%t\n",
		engVal,
		KivalasztottPort,
		webEnabled,
		webPort,
		int(ringTime.Seconds()),
		webLocalOnly,
	)
	for _, u := range webUsers {
		content += fmt.Sprintf(
			"web_user=%s|%s|%s\n",
			u.Username,
			u.PasswordHash,
			u.Role,
		)
	}

	shortTimesMu.RLock()
	for t := range shortTimes {
		content += fmt.Sprintf("short=%s\n", t)
	}
	shortTimesMu.RUnlock()

	audioSchedulesMu.RLock()
	for t, filename := range audioSchedules {
		content += fmt.Sprintf("audio=%s|%s\n", t, filename)
	}
	audioSchedulesMu.RUnlock()

	toggleMu.Lock()
	for _, t := range toggleQueue {
		state := "0"
		if t.State {
			state = "1"
		}

		content += fmt.Sprintf(
			"scheduled=%s,%s\n",
			t.Time.Format("060102 150405"),
			state,
		)
	}
	toggleMu.Unlock()

	os.WriteFile(configPath, []byte(content), 0644)
}
