package main

import (
	"expvar"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	router := httprouter.New()

	router.NotFound = http.HandlerFunc(app.notFoundResponse)

	fileServer := http.FileServer(http.Dir("data/parquet/rolling_returns"))

	router.Handler(http.MethodGet, "/data/parquet/rolling_returns/*filepath",
		http.StripPrefix("/data/parquet/rolling_returns/", fileServer))

	router.MethodNotAllowed = http.HandlerFunc(app.methodNotAllowedResponse)

	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.healthcheckHandler)

	router.HandlerFunc(http.MethodGet, "/v1/schemes", app.searchSchemesHandler)

	router.Handler(http.MethodGet, "/debug/vars", expvar.Handler())

	return (app.recoverPanic(router))
}
