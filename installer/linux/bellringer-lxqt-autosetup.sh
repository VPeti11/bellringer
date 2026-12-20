#!/bin/bash
set -e

export PATH=$PATH:/usr/local/sbin:/usr/sbin:/sbin

if [ "$EUID" -ne 0 ]; then
    exit 1
fi

if command -v apt-get &> /dev/null; then
    apt-get update
    apt-get install -y git sudo x11-xserver-utils wmctrl xdotool qterminal
elif command -v dnf &> /dev/null; then
    dnf install -y git sudo xset wmctrl xdotool qterminal
else
    echo "Nem támogatott csomagkezelő (sem apt-get, sem dnf nem található)."
    exit 1
fi

if ! id "bellringer" &>/dev/null; then
    /usr/sbin/useradd -m -s /bin/bash bellringer
fi

echo "bellringer ALL=(ALL) NOPASSWD:ALL" > /etc/sudoers.d/bellringer
chmod 0440 /etc/sudoers.d/bellringer

rm -rf /bellringer
git clone https://git.scariff.hu/vpeti/bellringer.git --depth 1 /bellringer

chown -R bellringer:bellringer /bellringer
chmod -R 777 /bellringer
chmod +x /bellringer/bellringer

cat << 'EOF' > /start.sh
#!/bin/bash
cd /bellringer
sudo rm -f log.txt
sudo ./bellringer || true
sudo systemctl restart sddm
EOF

chmod +x /start.sh

mkdir -p /etc/sddm.conf.d

cat << 'EOF' > /etc/sddm.conf.d/autologin.conf
[Autologin]
User=bellringer
Session=lxqt
EOF

USER_HOME="/home/bellringer"

mkdir -p "$USER_HOME/.config/lxqt"
mkdir -p "$USER_HOME/.config/autostart"
mkdir -p "$USER_HOME/.config/qterminal.org"
mkdir -p "$USER_HOME/.config/openbox"

cat << 'EOF' > "$USER_HOME/.config/autostart/bellringer.desktop"
[Desktop Entry]
Type=Application
Name=Bellringer
Exec=sh -c "qterminal -e /start.sh & sleep 2; xdotool search --onlyvisible --class qterminal | head -n 1 | xargs -r xdotool windowactivate --sync; xdotool search --onlyvisible --class qterminal | head -n 1 | xargs -r xdotool windowsize 100% 100%; wmctrl -r :ACTIVE: -b add,maximized_vert,maximized_horz"
Terminal=false
Hidden=false
EOF

cat << 'EOF' > "$USER_HOME/.config/autostart/xset-nodpms.desktop"
[Desktop Entry]
Type=Application
Name=Disable Screen Blanking
Exec=sh -c "xset s off; xset -dpms; xset s noblank"
Terminal=false
Hidden=false
EOF

cat << 'EOF' > "$USER_HOME/.config/autostart/lxqt-powermanagement.desktop"
[Desktop Entry]
Hidden=true
EOF

cat << 'EOF' > "$USER_HOME/.config/autostart/lxqt-xscreensaver-autostart.desktop"
[Desktop Entry]
Hidden=true
EOF

cat << 'EOF' > "$USER_HOME/.config/lxqt/lxqt-powermanagement.conf"
[General]
enableIdlenessWatcher=false
enableBatteryWatcher=false
enableLidWatcher=false
EOF

cat << 'EOF' > "$USER_HOME/.xscreensaver"
mode: off
lock: False
EOF

cat << 'EOF' > "$USER_HOME/.config/qterminal.org/qterminal.ini"
[General]
WindowMaximized=true
SaveSizeOnExit=false
EOF

if [ -f /etc/xdg/openbox/rc.xml ]; then
    cp /etc/xdg/openbox/rc.xml "$USER_HOME/.config/openbox/lxqt-rc.xml"

    sed -i 's|</applications>|  <application class="qterminal"><maximized>yes</maximized></application>\n</applications>|g' "$USER_HOME/.config/openbox/lxqt-rc.xml"
fi

chown -R bellringer:bellringer "$USER_HOME"

cat > /usr/local/bin/bellringer-check.sh <<'EOF'
#!/bin/bash

LOG_FILE="/bellringer/log.txt"
LIMIT=$((50 * 1024 * 1024))

if [ -f "$LOG_FILE" ]; then
    SIZE=$(stat -c%s "$LOG_FILE")

    if [ "$SIZE" -ge "$LIMIT" ]; then
        echo "Log file elérte az 50 MB-ot. Bellringer leállítása."
        pkill bellringer || true
    fi
fi
EOF

chmod +x /usr/local/bin/bellringer-check.sh

cat > /etc/systemd/system/bellringer-check.service <<'EOF'
[Unit]
Description=Bellringer log size checker

[Service]
Type=oneshot
ExecStart=/usr/local/bin/bellringer-check.sh
EOF

cat > /etc/systemd/system/bellringer-check.timer <<'EOF'
[Unit]
Description=Daily Bellringer log checker

[Timer]
OnCalendar=*-*-* 00:00:00
Persistent=true

[Install]
WantedBy=timers.target
EOF

systemctl daemon-reload
systemctl enable --now bellringer-check.timer

systemctl restart sddm
