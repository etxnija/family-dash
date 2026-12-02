#!/bin/sh
# Installs and configures unattended-upgrades on the Pi. Run as root on the Pi;
# `make setup-updates` copies it over and runs it with sudo. Safe to run again.
#
# Policy: updates from the Raspbian repository only (Debian stable for the
# ARMv6 Pi Zero: security fixes plus conservative bug fixes; Raspbian has no
# separate security repository, so "security only" is not possible), installed
# every night at 03:30 (Pi local time), with a reboot straight afterwards only
# when an update needs one. Raspberry Pi's own repository (kernel, firmware,
# Wi-Fi firmware) is not included: update those by hand with
# `sudo apt update && sudo apt full-upgrade`.
set -eu

APT_DROPIN=/etc/apt/apt.conf.d/52family-dash-unattended-upgrades
UPGRADE_TIMER_DIR=/etc/systemd/system/apt-daily-upgrade.timer.d
LISTS_TIMER_DIR=/etc/systemd/system/apt-daily.timer.d
CODENAME=$(. /etc/os-release && echo "$VERSION_CODENAME")

apt-get update -qq
DEBIAN_FRONTEND=noninteractive apt-get install -y unattended-upgrades

cat > "$APT_DROPIN" << 'CONF'
// Managed by family-dash (deploy/setup-updates.sh). Overrides 50unattended-upgrades.
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";

// Raspbian only (Debian stable rebuilt for ARMv6): drop the default origins, then allow just it.
// Raspberry Pi's own repository (o=Raspberry Pi Foundation) is deliberately not listed.
#clear Unattended-Upgrade::Origins-Pattern;
Unattended-Upgrade::Origins-Pattern {
        "origin=Raspbian,codename=${distro_codename},label=Raspbian";
};

// Reboot right after the upgrade, but only when an update asks for it.
Unattended-Upgrade::Automatic-Reboot "true";
Unattended-Upgrade::Automatic-Reboot-Time "now";
Unattended-Upgrade::Remove-Unused-Dependencies "false";
CONF

# Refresh the package lists at 03:00, install at 03:30 (the timers default to random times).
mkdir -p "$LISTS_TIMER_DIR" "$UPGRADE_TIMER_DIR"
cat > "$LISTS_TIMER_DIR/override.conf" << 'CONF'
[Timer]
OnCalendar=
OnCalendar=*-*-* 03:00
RandomizedDelaySec=5m
CONF
cat > "$UPGRADE_TIMER_DIR/override.conf" << 'CONF'
[Timer]
OnCalendar=
OnCalendar=*-*-* 03:30
RandomizedDelaySec=0
CONF

systemctl daemon-reload
systemctl enable --now apt-daily.timer apt-daily-upgrade.timer

# Guard: the allowed origin must exist in this Pi's apt sources, or nothing would ever be upgraded.
if ! apt-cache policy | grep -q "o=Raspbian,.*n=$CODENAME,l=Raspbian"; then
  echo "WARNING: no Raspbian repository for '$CODENAME' in the apt sources; the origin in $APT_DROPIN matches nothing." >&2
  echo "Check: apt-cache policy | grep 'o='" >&2
fi

echo
echo "== time zone (the timers use it; expect Europe/Stockholm) =="
timedatectl | grep -i "time zone" || true
echo
echo "== timers =="
systemctl list-timers 'apt-daily*' --no-pager
echo
echo "== what unattended-upgrades would do now (dry run; check the allowed origins) =="
unattended-upgrade --dry-run -d 2>&1 | grep -iE "^allowed origins|^packages that will be upgraded|no packages found|^upgrade result|^error" | head -n 10 || true
echo
echo "unattended-upgrades is set up."
