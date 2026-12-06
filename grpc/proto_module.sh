#!/bin/zsh
#!/bin/bash

PROTO_DIR=proto
OUT_DIR=gen/go

protoc \
  -I ${PROTO_DIR} \
  --go_out=${OUT_DIR} \
  --go_opt=paths=source_relative \
  --go-grpc_out=${OUT_DIR} \
  --go-grpc_opt=paths=source_relative \
  $(find ${PROTO_DIR} -name "*.proto")