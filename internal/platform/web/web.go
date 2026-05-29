package web

import (
	"net/http"
)

// HTMXRedirect redireciona a página inteira a partir de um fragmento HTMX.
// Necessário quando a sessão expira durante um hx-post: sem isso, o login
// seria injetado no fragmento em vez de navegar a página inteira.
func HTMXRedirect(w http.ResponseWriter, url string) {
	w.Header().Set("HX-Redirect", url)
	w.WriteHeader(http.StatusOK)
}

func Redirect(w http.ResponseWriter, r *http.Request, url string) {
	http.Redirect(w, r, url, http.StatusFound)
}

func Error(w http.ResponseWriter, status int, msg string) {
	http.Error(w, msg, status)
}
