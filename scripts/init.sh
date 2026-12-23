#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
if [ -e .env ]; then
  echo 'Existing .env kept.'
  exit 0
fi
umask 077
set -C
cat .env.example > .env
echo 'Set BOT_API_KEY and TELEGRAM_TOKEN in .env.'
