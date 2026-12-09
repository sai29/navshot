package main

import (
	"navshot/internal/store"
	"net/http"
	"strings"
)

func (app *application) searchSchemesHandler(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) < 2 {
		err := app.writeJSON(w, http.StatusOK, envelope{"schemes": []store.Scheme{}}, nil)
		if err != nil {
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	schemes, err := store.SearchSchemes(r.Context(), app.db, q, 20)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"schemes": schemes}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
