package api

import _ "embed"

//go:generate go run ./generate
//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -d ../cmd/server,../internal/controller/handlers,../internal/controller/dto,../internal/models -o . --outputTypes json --instanceName v1 --parseGoList=false

//go:embed openapi.yaml
var Specification []byte

//go:embed v1_swagger.json
var SpecificationV1 []byte
