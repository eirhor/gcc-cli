# gcc-cli
CLI tool for interacting with the admin endpoints of the GCC platform.

## Generate clients
Requires tool to be installed: `go get -tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest`

    1. Copy identity folder and its contents
    2. Update `openapi.json` for new service
    3. Update package name in `oapi-codegen.yaml` and `gen.go`
    4. Run `go generate ./features/clients/...` 
