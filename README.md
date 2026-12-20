# Bellringer – csengő / relé vezérlő rendszer

Scroll down for English

A Bellringer egy Go nyelven írt, terminálos és webes felülettel rendelkező időzített csengő- és relévezérlő rendszer, amely Raspberry Pi Pico soros kommunikációval és opcionális MP3 lejátszással működik.

Letöltés: [Bellringer letöltés](https://bellringer.scariff.hu)  
Vagy használd az `installer/` mappában található telepítőt.

---

# Funkciók

## Időzítések kezelése

* Napokra bontott időzítések (Monday–Sunday)
* HH:MM:SS formátum
* Több időzítésfájl kezelése
* Időzítések betöltése és mentése szövegfájlokba
* Webes és terminálos szerkesztés
* Időzített rendszer ki/be kapcsolás (`toggle queue`)

## Webes vezérlés

* Basic Authentication + szerepkör alapú jogosultságkezelés
* Többfelhasználós rendszer
* Viewer / Operator / Admin jogosultsági szintek
* IWS Webserver integrálva
* HTML alapú vezérlőfelület
* WebSocket alapú valós idejű státusz
* Valós idejű visszaszámlálás a következő csengésig
* API vezérlés

Elérhető API funkciók:

* HIGH / LOW GPIO vezérlés
* ENABLE / TOGGLE rendszer
* PULSE mód
* Hétvégi működés kapcsolása
* Rövid és hosszú csengés
* Időzítések kezelése
* Fájlkezelés
* Vészleállítás
* Időzített toggle események
* Felhasználók kezelése
* Rövid csengések kezelése

---

# Jogosultsági rendszer

## Viewer

* Státusz megtekintése
* Időzítések megtekintése
* Fájlok listázása
* Toggle lista megtekintése
* Felhasználók listázása

## Operator

Minden Viewer jogosultság +:

* Csengés indítása
* Pulse mód kapcsolása
* Időzítések hozzáadása/törlése
* Toggle események kezelése
* LOW vezérlés

## Admin

Minden Operator jogosultság +:

* HIGH vezérlés
* Rendszer engedélyezése/tiltása
* Új időzítésfájl létrehozása
* Időzítésfájl betöltése
* Rövid csengések kezelése
* Felhasználók hozzáadása/törlése
* Vészleállítás

---

# WebSocket funkciók

## `/ws`

Valós idejű státuszfrissítés:

* rendszer állapota
* pulse mód
* aktuális idő
* aktuális időzítésfájl
* következő esemény
* visszaszámlálás

## `/nextring-ws`

Kizárólag a következő csengés visszaszámlálása.

---

# API végpontok

## Állapot

* `/api/status`
* `/api/times`
* `/api/files`
* `/api/toggles`
* `/api/users`
* `/api/short-times`
* `/api/audio-schedules`
* `/api/local-audio-files`

## Vezérlés

* `/api/ring`
* `/api/ring-long`
* `/api/high`
* `/api/low`
* `/api/toggle`
* `/api/pulse`
* `/api/emergency-stop`

## Időzítések

* `/api/add-time`
* `/api/delete-time`

## Toggle queue

* `/api/add-toggle`
* `/api/delete-toggle`

Dátum/idő formátum:

```text
YYMMDD HHMMSS
```

Példa:

```text
260601 073000
```

## Felhasználó kezelés

* `/api/add-user`
* `/api/delete-user`

## Időponthoz rendelt hangok

* `/api/audio-schedules` – időpontokhoz rendelt hangok listázása
* `/api/local-audio-files` – a helyi MP3-fájlok listázása
* `/api/add-audio-schedule` – hang hozzárendelése egy időponthoz
* `/api/delete-audio-schedule` – hanghozzárendelés törlése

---

# Raspberry Pi Pico vezérlés

* Automatikus soros port felismerés
* Manuális portválasztás
* HIGH és LOW parancsok küldése
* Válaszok naplózása

Parancsok:

* HIGH
* LOW

---

# Hang lejátszás

* MP3 fájl lejátszás csengéskor
* Fade-out leállítás

## Időponthoz rendelt hangok

* Egyedi MP3-fájl rendelhető az egyes csengési időpontokhoz.
* Az időpont formátuma `HH:MM:SS`.
* Alapértelmezett hang: `ring.mp3`.
* A hangfájlok kizárólag a program melletti `sounds/` mappából választhatók ki.
* Kizárólag helyi MP3-fájlok használhatók.
* Hangfájlok feltöltése a webes felületen nem lehetséges.
* Az időpontokhoz rendelt hangok kezelhetők a webes felületen és a TUI `m` menüpontjában.
* A módosítások a konfigurációba mentődnek, így újraindítás után is megmaradnak.

Példa mappastruktúra:

```text
Bellringer/
├── Bellringer.exe
├── webconfig.txt
└── sounds/
    ├── ring.mp3
    ├── morning.mp3
    └── afternoon.mp3
```

---

# Impulzus mód

* Folyamatos HIGH/LOW váltás
* Manuális és automatikus működés

---

# Scheduler

A rendszer másodpercenként ellenőrzi:

* aktuális idő
* aktív időzítések
* toggle queue
* rendszer állapota

Egyezés esetén csengést indít vagy állapotot vált.

---

# Fájlkezelés

## Időzítés fájlok

Formátum:

```text
Monday=07:45:00,08:00:00
Tuesday=08:00:00
```

## Használt fájlok

* `serial.txt`
* `webconfig.txt`
* `short.txt`
* `log.txt`

---

# Web konfiguráció

A rendszer első indításkor `webconfig.txt` fájlt hoz létre.

Formátum:

```text
enabled=true
port=8074
username=admin
password_hash=...
```

---

# TUI felület

Fő menüpontok:

* Időzítések kezelése
* Rendszer engedélyezése
* Impulzus mód
* Fejlesztői konzol
* Időzítés fájl kiválasztás
* Hétvégi működés
* Webszerver vezérlés
* Rövid csengések
* Vészleállítás
* Időponthoz rendelt hangok kezelése (`m` menü)

---

# Vészleállítás

A vészleállítás:

* minden működést leállít
* kikapcsolja a pulse módot
* bezárja a webszervert
* letiltja a rendszert

---

## Telepítés és automatikus indítás (Linux) - Ajánlott környezet

Ha a programot Linux környezetben, friss **Debian 13** rendszeren szeretné használni és automatizálni, kövesse az alábbi lépéseket:

1. Telepítsen egy friss **Debian 13** operációs rendszert **LXQt** asztali környezettel.
2. Töltse le a `bellringer-lxqt-autosetup.sh` scriptet
3. Futtassa a telepítő és beállító szkriptet rendszergazdai (`sudo`) jogosultsággal:

   ```bash
   chmod +x bellringer-lxqt.sh
   sudo ./bellringer-lxqt.sh

---

## Automatikus indítás bejelentkezéskor (Windows)

Ha szeretné, hogy a program a számítógép bekapcsolása és a felhasználó bejelentkezése után automatikusan elinduljon, kövesse az alábbi lépést:

1. Nyissa meg a projekt mappáját vagy git repoját.
2. Kattintson duplán a **`startup.bat`** fájlra.

A szkript automatikusan létrehoz egy parancsikont a Windows Indítópult (Startup) mappájában, így a program minden bejelentkezéskor elindul.

---

# Licenc

[CC BY-NC-ND 4.0 licenc (HU)](https://creativecommons.org/licenses/by-nc-nd/4.0/deed.hu)

Ez a licenc a projekt összes korábbi verziójára is vonatkozik.

© Vaskó Péter, SCARIFF.HU
JOGOK FENTTARTVA!
Kizárólagos CC-BY-NC-ND licensz alatt!

A kiadvány és szoftver szabadon terjeszthető, viszont minden módosítás szigorúan tiltott!

A szoftver és dokumentáció használata módosított környezetben súlyos licencszerződés szegés, szoftver működésének azonnali visszavételével járhat!

A szoftver használatával automatikusan elfogadja a licencszerződést


---

# Karbantartó

VPETI  
Öveges Technikum

---

# Bellringer – bell / relay control system

Bellringer is a Go-based terminal and web-controlled scheduled bell and relay control system that works with Raspberry Pi Pico serial communication and optional MP3 playback.

Download: [Bellringer download](https://git.scariff.hu/vpeti/bellringer/archive/main.zip)  
Or use the installer in the `installer/` folder.

---

# Features

## Schedule management

* Day-based scheduling (Monday–Sunday)
* HH:MM:SS format
* Multiple schedule file support
* Load/save schedules from text files
* Terminal and web editing
* Scheduled enable/disable queue

## Web control

* Basic Authentication + role-based permissions
* Multi-user system
* Viewer / Operator / Admin roles
* IWS Webserver integration
* HTML-based control interface
* WebSocket-based real-time status
* Live countdown to next bell
* API control

Available API functions:

* HIGH / LOW GPIO control
* ENABLE / TOGGLE system
* PULSE mode
* Weekend mode toggle
* Short and long ring triggers
* Schedule management
* File management
* Emergency stop
* Scheduled toggle queue
* User management
* Short-ring management

---

# Permission system

## Viewer

* View system status
* View schedules
* View files
* View toggle queue
* View users

## Operator

All Viewer permissions plus:

* Trigger ringing
* Toggle pulse mode
* Add/remove schedules
* Manage toggle events
* LOW control

## Admin

All Operator permissions plus:

* HIGH control
* Enable/disable system
* Create schedule files
* Load schedule files
* Manage short rings
* Add/remove users
* Emergency stop

---

# WebSocket endpoints

## `/ws`

Real-time status updates:

* system state
* pulse mode
* current time
* active schedule file
* next event
* countdown

## `/nextring-ws`

Dedicated next-ring countdown WebSocket.

---

# API endpoints

## Status

* `/api/status`
* `/api/times`
* `/api/files`
* `/api/toggles`
* `/api/users`
* `/api/short-times`
* `/api/audio-schedules`
* `/api/local-audio-files`

## Control

* `/api/ring`
* `/api/ring-long`
* `/api/high`
* `/api/low`
* `/api/toggle`
* `/api/pulse`
* `/api/emergency-stop`

## Schedule management

* `/api/add-time`
* `/api/delete-time`

## Toggle queue

* `/api/add-toggle`
* `/api/delete-toggle`

Datetime format:

```text
YYMMDD HHMMSS
```

Example:

```text
260601 073000
```

## User management

* `/api/add-user`
* `/api/delete-user`

## Audio schedules

* `/api/audio-schedules` – list audio assignments
* `/api/local-audio-files` – list local MP3 files
* `/api/add-audio-schedule` – assign a sound to a specific time
* `/api/delete-audio-schedule` – remove an audio assignment

---

# Raspberry Pi Pico control

* Automatic serial port detection
* Manual port selection
* HIGH/LOW command sending
* Serial response logging

Commands:

* HIGH
* LOW

---

# Audio playback

* MP3 playback during bell events
* Fade-out stop effect

## Sounds assigned to specific times

* Individual MP3 files can be assigned to specific ringing times.
* Time format: `HH:MM:SS`.
* Default sound: `ring.mp3`.
* Audio files can only be selected from the local `sounds/` directory next to the program.
* Only local MP3 files are supported.
* Uploading audio files through the web interface is not supported.
* Audio assignments can be managed through the web interface and the TUI `m` menu.
* Changes are saved to the configuration and persist after restarting the application.

Example directory structure:

```text
Bellringer/
├── Bellringer.exe
├── webconfig.txt
└── sounds/
    ├── ring.mp3
    ├── morning.mp3
    └── afternoon.mp3
```

---

# Pulse mode

* Continuous HIGH/LOW switching
* Manual and automatic operation

---

# Scheduler

The scheduler checks every second:

* current time
* active schedules
* toggle queue
* system state

On match, it triggers ringing or changes system state.

---

# File management

## Schedule files

Format:

```text
Monday=07:45:00,08:00:00
Tuesday=08:00:00
```

## Used files

* `serial.txt`
* `webconfig.txt`
* `short.txt`
* `log.txt`

---

# Web configuration

On first startup the program creates a `webconfig.txt` file.

Format:

```text
enabled=true
port=8074
username=admin
password_hash=...
```

---

# TUI interface

Main menu:

* Schedule management
* System enable/disable
* Pulse mode
* Developer console
* Schedule file selection
* Weekend mode
* Web server control
* Short rings
* Emergency stop
* Audio schedule management (`m` menu)

---

# Emergency stop

Emergency stop:

* stops all operations
* disables pulse mode
* shuts down the webserver
* disables the system

---

## Installation and Auto-Start (Linux) - Recommended Environment

If you want to use and automate the program in a Linux environment on a fresh **Debian 13** system, follow these steps:

1. Install a fresh **Debian 13** operating system with the **LXQt** desktop environment.
2. Download the `bellringer-lxqt.sh` script.
3. Run the installation and setup script with administrator (`sudo`) privileges:

   ```bash
   chmod +x bellringer-lxqt.sh
   sudo ./bellringer-lxqt.sh

---

## Automatic Startup on Login (Windows)

If you want the program to launch automatically after the computer turns on and the user logs in, follow these steps:

1. Open the project folder or git repository.
2. Double-click the **`startup.bat`** file.

The script will automatically create a shortcut in the Windows Startup folder, ensuring the program runs every time you log in.

---

# License

[CC BY-NC-ND 4.0 license (EN)](https://creativecommons.org/licenses/by-nc-nd/4.0/deed.en)

This license applies to all previous project versions as well.

© Vaskó Péter, SCARIFF.HU
ALL RIGHTS RESERVED!
Licensed exclusively under CC-BY-NC-ND!

This publication and software may be freely distributed; however, any modification is strictly prohibited!

Using the software and documentation in a modified environment constitutes a serious breach of the license agreement and may result in the immediate revocation of the right to use the software!

By using the software, you automatically accept the license agreement.

---

# Maintainer

VPETI  
Öveges Technical School
