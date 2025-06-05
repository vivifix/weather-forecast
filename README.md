# Weather Forecast Service

A simple Go HTTP server that provides weather forecasts using the National Weather Service API.

## Features

- Accepts latitude and longitude coordinates
- Returns the short forecast for the specified area
- Provides temperature characterization (hot, cold, or moderate)

## Running Server
```shell
go run main.go
curl http://localhost:8080/weather/31.1241/-97.9031
```