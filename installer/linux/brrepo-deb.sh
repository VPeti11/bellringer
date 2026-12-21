#!/bin/bash
set -euo pipefail

REPO_NAME="Bellringer DEB Repository"
REPO_URL="http://repo.scariff.hu/br-repo/deb"
KEY_URL="${REPO_URL}/pub.asc"
KEYRING="/usr/share/keyrings/scariff-archive-keyring.gpg"
SOURCE_FILE="/etc/apt/sources.list.d/scariff.list"
EXPECTED_FINGERPRINT="F0277BADD2A5D8EE149488FE901B330BE71EFF59"

if [[ $EUID -ne 0 ]]; then
    echo "Please run as root: sudo $0"
    exit 1
fi

if ! command -v apt-get >/dev/null 2>&1; then
    echo "Error: Debian or Ubuntu with APT is required."
    exit 1
fi

for cmd in curl gpg awk; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
        echo "Error: Missing required command: $cmd"
        exit 1
    fi
done

ARCH=$(dpkg --print-architecture)

if [[ "$ARCH" != "amd64" ]]; then
    echo "Error: This repository currently supports amd64 only."
    exit 1
fi

KEY_TMP=$(mktemp)
trap 'rm -f "$KEY_TMP"' EXIT

echo "==> Downloading Scariff public key..."
curl --fail --silent --show-error --location \
    "$KEY_URL" -o "$KEY_TMP"

echo "==> Checking signing key fingerprint..."

FINGERPRINT=$(gpg --batch --show-keys --with-colons "$KEY_TMP" |
    awk -F: '$1 == "fpr" { print $10; exit }')

if [[ "$FINGERPRINT" != "$EXPECTED_FINGERPRINT" ]]; then
    echo "Error: Public key fingerprint does not match!"
    echo "Expected: $EXPECTED_FINGERPRINT"
    echo "Received: $FINGERPRINT"
    exit 1
fi

echo "==> Installing repository signing key..."
install -d -m 755 /usr/share/keyrings

gpg --batch --yes --dearmor \
    --output "$KEYRING" "$KEY_TMP"

chmod 644 "$KEYRING"

echo "==> Configuring APT repository..."

cat > "$SOURCE_FILE" <<EOF2
deb [arch=amd64 signed-by=${KEYRING}] ${REPO_URL} stable main
EOF2

chmod 644 "$SOURCE_FILE"

echo "==> Updating package lists..."
apt-get update

echo
echo "==> Available Scariff packages:"
apt-cache policy \
    bellringer \
    bellringer-validator \
    bellringer-lxqt-autosetup

echo
echo "Scariff DEB repository successfully configured!"
echo
echo "Install Bellringer:"
echo "  sudo apt install bellringer"
echo
echo "Install all packages:"
echo "  sudo apt install bellringer bellringer-validator bellringer-lxqt-autosetup"
