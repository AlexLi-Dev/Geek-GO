#!/bin/zsh
# protoc 编译器
# macOS
brew install protobuf

sleep 3
# 查看版本
protoc --version

sleep 3

go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

sleep 3

which protoc-gen-go
which protoc-gen-go-grpc