# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2025-2026 Noble Factor. All rights reserved.

BINARY := bin/Start-AgentSession

.PHONY: build test vet

build:
	go build -trimpath -o $(BINARY) .

test:
	go test ./...

vet:
	go vet ./...
