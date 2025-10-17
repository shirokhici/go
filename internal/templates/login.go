package templates

import (
    "html/template"
    "lite/web/views"
)

// LoginTemplate mengembalikan template yang telah diparsing untuk halaman login.
func LoginTemplate() *template.Template {
    tmpl := template.Must(template.New("login").Parse(views.LoginHTML))
    return tmpl
}