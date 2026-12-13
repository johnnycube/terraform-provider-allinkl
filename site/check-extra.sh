#!/usr/bin/env bash
# What shared/check.sh runs for this site alone: the reference of the provider matches docs/.
set -euo pipefail
"$(dirname "$0")/provider-reference.py" --check
echo "The reference matches docs/."
