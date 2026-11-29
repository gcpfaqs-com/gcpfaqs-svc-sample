#!/bin/bash

cd "$(dirname "$0")/../.." || exit 1

SERVER_ADDRESS=":8999" \
DATABASE_DSN="host=localhost port=5431 user=postgres password=postgres dbname=gcpfaqs-svc-replacemes_test sslmode=disable" \
go run cmd/rest/main.go

 