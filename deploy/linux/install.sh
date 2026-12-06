#!/usr/bin/env bash
# Installation du serveur NEX OlliOlli sur un VPS Linux (Debian/Ubuntu ou
# equivalent avec systemd), avec demarrage automatique au boot.
#
#   git clone https://github.com/Protarium-Network/OlliOlli.git olliolli-nex && cd olliolli-nex
#   sudo bash deploy/linux/install.sh
#
# Le script :
#   1. verifie Docker et le plugin Compose (propose de les installer) ;
#   2. copie le serveur dans /opt/nex-olliolli ;
#   3. cree /opt/nex-olliolli/.env s'il n'existe pas (IP publique, mots de
#      passe generes, secrets de l'account-server demandes) ;
#   4. construit l'image et installe le service systemd nex-olliolli ;
#   5. ouvre UDP 60510-60511 si ufw est actif.
# Relancer le script ne remplace pas un .env existant.
set -euo pipefail

INSTALL_DIR=/opt/nex-olliolli
SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

if [ "$(id -u)" -ne 0 ]; then
    echo "Lancer avec sudo : sudo bash deploy/linux/install.sh" >&2
    exit 1
fi

# --- 1. Docker ---------------------------------------------------------------
if ! command -v docker >/dev/null 2>&1 || ! docker compose version >/dev/null 2>&1; then
    echo "Docker ou le plugin Compose est absent."
    read -r -p "Installer Docker avec le script officiel (https://get.docker.com) ? [o/N] " answer
    if [ "${answer,,}" = "o" ]; then
        curl -fsSL https://get.docker.com -o /tmp/get-docker.sh
        sh /tmp/get-docker.sh
        rm -f /tmp/get-docker.sh
    else
        echo "Installez Docker Engine et le plugin Compose, puis relancez ce script." >&2
        exit 1
    fi
fi
systemctl enable --now docker

# --- 2. Fichiers ---------------------------------------------------------------
mkdir -p "$INSTALL_DIR"
if [ "$SRC_DIR" != "$INSTALL_DIR" ]; then
    # Copie tout sauf un .env local eventuel (celui de /opt est conserve).
    tar -C "$SRC_DIR" --exclude=./.env --exclude=./.git -cf - . | tar -C "$INSTALL_DIR" -xf -
fi
cd "$INSTALL_DIR"

# --- 3. .env -------------------------------------------------------------------
if [ ! -f .env ]; then
    detected_ip="$(curl -4 -fsS --max-time 5 https://ifconfig.me || true)"
    read -r -p "IP publique du VPS [${detected_ip}] : " public_ip
    public_ip="${public_ip:-$detected_ip}"
    if [ -z "$public_ip" ]; then
        echo "IP publique manquante." >&2
        exit 1
    fi

    echo "Les deux secrets suivants doivent etre IDENTIQUES a ceux de l'account-server"
    echo "(PN_NEX_TOKEN_AES_KEY et PN_NEX_PASSWORD_SECRET dans Account-Server/.env)."
    read -r -s -p "PN_NEX_TOKEN_AES_KEY (64 caracteres hex) : " aes_key; echo
    read -r -s -p "PN_NEX_PASSWORD_SECRET (hex) : " password_secret; echo
    if ! [[ "$aes_key" =~ ^[0-9a-fA-F]{64}$ ]] || ! [[ "$password_secret" =~ ^[0-9a-fA-F]{64,}$ ]]; then
        echo "Secrets invalides (hexadecimal attendu)." >&2
        exit 1
    fi

    read -r -p "Decalage du Daily Grind en jours [1] : " offset
    offset="${offset:-1}"

    umask 077
    cat > .env <<EOF
PN_OLLI_SECURE_HOST=${public_ip}
OLLI_POSTGRES_PASSWORD=$(openssl rand -hex 32)
PN_OLLI_KERBEROS_PASSWORD=$(openssl rand -hex 16)
PN_OLLI_LOCAL_MODE=0
PN_OLLI_NEX_TOKEN_AES_KEY=${aes_key}
PN_OLLI_NEX_PASSWORD_SECRET=${password_secret}
PN_OLLI_DAILY_OFFSET_DAYS=${offset}
EOF
    echo ".env cree dans ${INSTALL_DIR}"
else
    echo ".env existant conserve"
fi
chmod 600 .env

# --- 4. Image et service ---------------------------------------------------------
docker compose build
install -m 644 deploy/linux/nex-olliolli.service /etc/systemd/system/nex-olliolli.service
systemctl daemon-reload
systemctl enable --now nex-olliolli.service

# --- 5. Pare-feu -------------------------------------------------------------------
if command -v ufw >/dev/null 2>&1 && ufw status | grep -q "Status: active"; then
    ufw allow 60510:60511/udp
fi

echo
docker compose ps
echo
echo "Serveur installe. Ports a ouvrir chez l'hebergeur : UDP 60510 et 60511."
echo "Logs : cd ${INSTALL_DIR} && docker compose logs -f nex"
