#!/usr/bin/env bash
set -euo pipefail

REPO_ID="bellringer"
REPO_NAME="Bellringer RPM Repository"
REPO_URL="https://repo.scariff.hu/br-repo/rpm/"
KEY_URL="https://repo.scariff.hu/pub.asc"
REPO_FILE="/etc/yum.repos.d/${REPO_ID}.repo"
KEY_TMP="$(mktemp)"

cleanup() {
    rm -f "$KEY_TMP"
}
trap cleanup EXIT

if [[ $EUID -ne 0 ]]; then
    echo "Please run as root: sudo $0"
    exit 1
fi

if ! command -v rpm >/dev/null 2>&1 ||
   ! command -v dnf >/dev/null 2>&1; then
    echo "Error: This installer requires an RPM/DNF-based Linux distribution."
    exit 1
fi

if ! command -v curl >/dev/null 2>&1; then
    echo "Error: curl is required. Install it with:"
    echo "  sudo dnf install curl"
    exit 1
fi

echo "==> Downloading Bellringer public key..."
curl --fail --silent --show-error --location \
    "$KEY_URL" -o "$KEY_TMP"

if [[ ! -s "$KEY_TMP" ]]; then
    echo "Error: The public key download is empty."
    exit 1
fi

echo "==> Importing Bellringer signing key..."
rpm --import "$KEY_TMP"

echo "==> Configuring Bellringer repository..."
mkdir -p /etc/yum.repos.d

cat > "$REPO_FILE" <<EOF
[${REPO_ID}]
name=${REPO_NAME}
baseurl=${REPO_URL}
enabled=1
gpgcheck=1
repo_gpgcheck=1
gpgkey=${KEY_URL}
EOF

echo "==> Refreshing repository metadata..."
dnf clean metadata --disablerepo="*" --enablerepo="${REPO_ID}"
dnf makecache --refresh --repo="${REPO_ID}"

echo
echo "==> Available Bellringer packages:"
dnf repoquery --repoid="${REPO_ID}" \
    bellringer \
    bellringer-validator \
    bellringer-lxqt-autosetup

echo
echo "Bellringer repository successfully configured!"
echo
echo "Repository: ${REPO_URL}"
echo
echo "Install Bellringer with:"
echo "  sudo dnf install bellringer"
echo
echo "Install all three packages with:"
echo "  sudo dnf install bellringer bellringer-validator bellringer-lxqt-autosetup"
