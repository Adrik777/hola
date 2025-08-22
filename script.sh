#!/bin/bash
docker compose down
docker container prune -y
docker compose up -d
cd ./hola
go test ./... -v
cd ..