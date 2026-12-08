# apicore

Package with set of helper functions to create a rest api.

# Installation

Run in yout terminal `go get -u github.com/sanservices/apicore/v2`

# Description

There are different packages

## errs

* Package contains custom errors for api

examples:

```go
return helper.RespondError(c, http.StatusInternalServerError, errs.NewNoTemplateErr())
```

```go
return helper.RespondError(c, http.StatusInternalServerError, errs.NewExecTemplateErr())
```

## helper

Some basic set of helper functions

examples:

```go
return helper.RespondError(c, http.StatusBadRequest, errors.New("getExtendedInfo param must be boolean"))
```

```go
return helper.RespondOk(c, map[string]string{"ping":"pong"})
```

Decoding request data (`DecodeQueryParams` and `DecodePathParams` use `echo.DefaultBinder.Bind`, `DecodeBody` decodes JSON):

```go
var query ListRequest
if err := helper.DecodeQueryParams(c, &query); err != nil {
	return helper.RespondError(c, http.StatusBadRequest, err)
}
```

```go
var path GetRequest
if err := helper.DecodePathParams(c, &path); err != nil {
	return helper.RespondError(c, http.StatusBadRequest, err)
}
```

```go
var body CreateRequest
if err := helper.DecodeBody(c, &body); err != nil {
	return helper.RespondError(c, http.StatusBadRequest, err)
}
```

## validator

Wraps go-playground/validator. Field names in errors come from the `json` struct tag, and errors are `errs.ServiceError` values that can be passed straight to `helper.RespondError`.

examples:

```go
v := validator.NewValidator()

if err := v.Struct(body); err != nil {
	return helper.RespondError(c, http.StatusBadRequest, err)
}
```

```go
if err := v.Var("email", email, "required,email"); err != nil {
	return helper.RespondError(c, http.StatusBadRequest, err)
}
```

Messages for failing fields that share a json name are merged into one property. Example response body:

```json
{"errors":[{"message":"problems with input data","code":"input/property_errors","properties":[{"property":"name","message":["required, cannot be empty"]}]}]}
```

## middleware

Those middlewares should be added to echo router in every microservice, in this order: `EnrichContext`, `RequestLogger`. `EnrichContext` also sets the `X-Request-Id` response header.

> `SetCustomHeaders` is deprecated and does nothing; remove it from your router.

examples:

```go
package api

import (
	"context"
	"fmt"
	"github.com/labstack/echo/v5"
	echoMW "github.com/labstack/echo/v5/middleware"
	apicoreMW "github.com/sanservices/apicore/v2/middleware"
	logger "github.com/sanservices/apilogger/v2"
)

// RegisterRoutes iterates over handlers and registers them in given echo server instance
func RegisterRoutes(e *echo.Echo, handlers []Handler) {
	e.Use(apicoreMW.EnrichContext)
	e.Use(apicoreMW.RequestLogger)
	e.Use(echoMW.Recover())

	for _, h := range handlers {
		h.RegisterRoutes(e.Group(""))
	}

	var routeList []string
	// Make an array of routes(formatted strings)
	for _, r := range e.Routes() {
		routeList = append(routeList, fmt.Sprintf(" [%s] %s ;", r.Method, r.Path))
	}
	logger.InfoWF(context.TODO(), logger.LogCatRouterInit, &logger.Fields{"routes": routeList})
}
```

## interceptor

gRPC equivalents of the `middleware` package. Register them in the same order, for both unary and streaming calls:

```go
import (
	apicoreIC "github.com/sanservices/apicore/v2/interceptor"
	"google.golang.org/grpc"
)

s := grpc.NewServer(
	grpc.ChainUnaryInterceptor(
		apicoreIC.EnrichContextUnary,
		apicoreIC.RequestLoggerUnary,
	),
	grpc.ChainStreamInterceptor(
		apicoreIC.EnrichContextStream,
		apicoreIC.RequestLoggerStream,
	),
)
```

Request metadata read: `x-request-id` (generated if absent), `api-key`, `session`, `x-real-ip` (falls back to the peer address). The request id is returned as an `x-request-id` response header.
