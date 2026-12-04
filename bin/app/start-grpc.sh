#!/bin/bash
set -euo pipefail
IFS=$'\n\t'

echo 
echo "# ============================================="
echo "#  __  __  ____  _  __"
echo "# |  \\/  |  _ \\| |/ /"
echo "# | \\  / | | | | ' / "
echo "# | |\\/| | | | |  <  "
echo "# | |  | | |_| | . \\ "
echo "# |_|  |_|____/|_|\\_\\"
echo "#                                   "
echo "#  Creador: Marco Antonio - markitos      "
echo "# ============================================="
echo "#  🥷 (mArKit0sDevSecOpsKit) 🗡️"
echo "#  Markitos DevSecOps Kulture"
echo "# ============================================="
echo 
cd "$(dirname "$0")/../.." || exit 1

SERVER_ADDRESS=":8999" \
DATABASE_DSN="host=localhost port=5431 user=postgres password=postgres dbname=gcpfaqs-svc-replacemes_test sslmode=disable" \
go run cmd/grpc/main.go

 