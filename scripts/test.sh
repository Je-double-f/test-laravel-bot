#!/bin/sh
# This stage compiles and runs only the self-contained Go tests.
set -eu
cd "$(dirname "$0")/.."
docker build --target tests --no-cache -f dockerfile .
