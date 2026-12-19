module github.com/martinpetrdev/BegoniaUI

go 1.26.11

require github.com/moriyoshi/gpui-go v0.0.5

require (
	github.com/moriyoshi/sable v0.0.0-20260726045720-0c6fe56eb099 // indirect
	google.golang.org/protobuf v1.36.11 // indirect
	gpui-go.dev/__binary/darwin/amd64 v0.0.5 // indirect
	gpui-go.dev/__binary/darwin/arm64 v0.0.5 // indirect
	gpui-go.dev/__binary/linux/amd64 v0.0.5 // indirect
	gpui-go.dev/__binary/linux/arm64 v0.0.5 // indirect
	gpui-go.dev/__binary/windows/amd64 v0.0.5 // indirect
	gpui-go.dev/__binary/windows/arm64 v0.0.5 // indirect
)

replace github.com/moriyoshi/gpui-go => ./gpui-go
