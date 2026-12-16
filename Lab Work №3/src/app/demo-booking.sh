#!/bin/sh
set -eu

# Ближайший целый час через сутки. Повтор в течение часа проверяет конфликт.
start_epoch=$(( ($(date +%s) / 3600 + 25) * 3600 ))
start=$(date -u -d "@$start_epoch" +%Y-%m-%dT%H:%M:%SZ)
end=$(date -u -d "@$((start_epoch + 3600))" +%Y-%m-%dT%H:%M:%SZ)
body=$(printf '{"starts_at":"%s","ends_at":"%s","resources":[10,11],"purpose":"Рабочая встреча"}' "$start" "$end")

exec wget -S -O - --header='Authorization: Bearer member_demo' \
  --header='Content-Type: application/json' --post-data="$body" \
  http://127.0.0.1:8080/projects/1/bookings
