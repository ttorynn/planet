#!/bin/bash

cd web
bun run build
cd ..
go build
./planet
