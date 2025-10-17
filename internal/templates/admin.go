package templates

import (
    "html/template"
    
    "lite/web/views"
)

// AdminTemplate mengembalikan template yang telah diparsing untuk halaman admin.
func AdminTemplate() *template.Template {
    tmpl := template.Must(template.New("admin").Funcs(template.FuncMap{
        "inc": func(i int) int { return i + 1 },
        "last4": func(s string) string {
            r := []rune(s)
            if len(r) <= 4 {
                return s
            }
            return string(r[len(r)-4:])
        },
        "first8": func(s string) string {
            r := []rune(s)
            if len(r) <= 8 {
                return s
            }
            return string(r[:8])
        },
        "last8": func(s string) string {
            r := []rune(s)
            if len(r) <= 8 {
                return s
            }
            return string(r[len(r)-8:])
        },
    }).Parse(views.AdminHTML))
    return tmpl
}