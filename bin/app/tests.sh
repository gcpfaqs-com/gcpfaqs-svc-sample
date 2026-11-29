#!/bin/bash

cd "$(dirname "$0")/../.." || exit 1

POSTGRES_TEST_DSN="host=localhost port=5431 user=postgres password=postgres dbname=gcpfaqs-svc-replacemes_test sslmode=disable" \
	go test -count=1 ./...
