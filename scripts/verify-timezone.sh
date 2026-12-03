#!/bin/sh
# Verify that the timezone settings actually reached the running processes.
# Run on the server (PM2 deployment), not inside CI.
#
#   sh scripts/verify-timezone.sh
#
set -u

TZ_EXPECTED="${TZ_EXPECTED:-Asia/Jakarta}"
PM2_NAMES="${PM2_NAMES:-prod-carbonara-backend staging-carbonara-backend}"

echo "=== 1. OS clock ==="
timedatectl 2>/dev/null || date
echo

echo "=== 2. tzdata available to the Go binary (CGO_ENABLED=0) ==="
if [ -r "/usr/share/zoneinfo/$TZ_EXPECTED" ]; then
  echo "OK   /usr/share/zoneinfo/$TZ_EXPECTED exists"
else
  echo "FAIL /usr/share/zoneinfo/$TZ_EXPECTED missing -> Go silently uses UTC."
  echo "     Fix: apt-get install -y tzdata"
fi
echo

echo "=== 3. TZ inside the running backend process ==="
found=0
for name in $PM2_NAMES; do
  pid=""
  if command -v pm2 > /dev/null 2>&1; then
    pid=$(pm2 pid "$name" 2>/dev/null | head -1 | tr -d '[:space:]')
    [ "$pid" = "0" ] && pid=""
  fi
  if [ -z "$pid" ] && command -v pgrep > /dev/null 2>&1; then
    pid=$(pgrep -f 'app serve' 2>/dev/null | head -1)
  fi
  [ -z "$pid" ] && continue
  found=1
  env_tz=$(tr '\0' '\n' < "/proc/$pid/environ" 2>/dev/null | sed -n 's/^TZ=//p')
  if [ -z "$env_tz" ]; then
    echo "FAIL $name (pid $pid) has no TZ set -> Go uses UTC."
    echo "     Fix: pm2 delete $name && TZ=$TZ_EXPECTED pm2 start ..."
  elif [ "$env_tz" = "$TZ_EXPECTED" ]; then
    echo "OK   $name (pid $pid) TZ=$env_tz"
  else
    echo "WARN $name (pid $pid) TZ=$env_tz (expected $TZ_EXPECTED)"
  fi
done
[ "$found" -eq 0 ] && echo "INFO no matching PM2 process found (set PM2_NAMES=...)"
echo

echo "=== 4. Postgres session timezone ==="
echo "Run inside the DB (adjust credentials):"
echo "  psql -h 127.0.0.1 -U postgres -d carbonara -c 'SHOW timezone;'"
echo "Expected: $TZ_EXPECTED"
