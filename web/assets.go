// Package web embeds and renders Redoubt's static assets and HTML templates.
// Everything here is compiled into the binary via go:embed — no runtime
// filesystem or network dependency.
package web

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"net/url"
	"runtime"
	"strings"
)

//go:embed static
var StaticFS embed.FS

//go:embed templates
var templatesFS embed.FS

var (
	base  *template.Template
	pages = map[string]*template.Template{}
	frags *template.Template
)

// pageFiles lists, for each full page, the layout content file plus any
// fragment files it references via {{template "..."}}.
var pageFiles = map[string][]string{
	"dashboard": {"templates/dashboard.html"},
	"settings":  {"templates/settings_form.html"},
	"food":      {"templates/food_list.html", "templates/food_table.html", "templates/food_form.html"},
	"water":     {"templates/water_list.html", "templates/water_table.html", "templates/water_form.html"},

	"armory_firearms":    {"templates/armory_firearms_list.html", "templates/armory_firearms_table.html", "templates/armory_firearms_form.html", "templates/armory_tabs.html"},
	"armory_ammo":        {"templates/armory_ammo_list.html", "templates/armory_ammo_table.html", "templates/armory_ammo_form.html", "templates/armory_tabs.html"},
	"armory_magazines":   {"templates/armory_magazines_list.html", "templates/armory_magazines_table.html", "templates/armory_magazines_form.html", "templates/armory_tabs.html"},
	"armory_maintenance": {"templates/armory_maintenance_list.html", "templates/armory_maintenance_table.html", "templates/armory_maintenance_form.html", "templates/armory_tabs.html"},

	"comms_frequencies": {"templates/comms_frequencies_list.html", "templates/comms_frequencies_table.html", "templates/comms_frequencies_form.html", "templates/comms_tabs.html"},
	"comms_contacts":    {"templates/comms_contacts_list.html", "templates/comms_contacts_table.html", "templates/comms_contacts_form.html", "templates/comms_tabs.html"},
	"comms_nets":        {"templates/comms_nets_list.html", "templates/comms_nets_table.html", "templates/comms_nets_form.html", "templates/comms_tabs.html"},
	"comms_messages":    {"templates/comms_messages_list.html", "templates/comms_messages_table.html", "templates/comms_messages_form.html", "templates/comms_tabs.html"},
	"comms_reports":     {"templates/comms_reports_list.html", "templates/comms_reports_table.html", "templates/comms_reports_form.html", "templates/comms_tabs.html"},
}

// fragmentFiles are parsed into a standalone set for direct HTMX partial
// responses (no layout wrapper).
var fragmentFiles = []string{
	"templates/food_table.html",
	"templates/food_form.html",
	"templates/water_table.html",
	"templates/water_form.html",
	"templates/settings_form.html",

	"templates/armory_firearms_table.html",
	"templates/armory_firearms_form.html",
	"templates/armory_ammo_table.html",
	"templates/armory_ammo_form.html",
	"templates/armory_magazines_table.html",
	"templates/armory_magazines_form.html",
	"templates/armory_maintenance_table.html",
	"templates/armory_maintenance_form.html",

	"templates/comms_frequencies_table.html",
	"templates/comms_frequencies_form.html",
	"templates/comms_contacts_table.html",
	"templates/comms_contacts_form.html",
	"templates/comms_nets_table.html",
	"templates/comms_nets_form.html",
	"templates/comms_messages_table.html",
	"templates/comms_messages_form.html",
	"templates/comms_reports_table.html",
	"templates/comms_reports_form.html",
}

// appVersion is set once at startup via SetVersion and exposed to
// templates via the "version" func. It defaults to "dev" so templates
// still render sensibly if SetVersion is never called.
var appVersion = "dev"

// SetVersion records the running binary's version string for display in
// templates (e.g. the footer). Call once from main before serving requests.
func SetVersion(v string) {
	appVersion = v
}

// feedbackMailto builds a mailto: link, prefilled with the running
// version and platform, for the "report a bug / suggest a feature" footer
// link. Building and encoding it here (rather than in the template) keeps
// URL-encoding of the version string correct even if it contains
// characters like "+" from a `git describe` build (e.g. v1.2.0-3-gabcdef).
//
// url.Values.Encode() form-encodes spaces as "+", but mailto: (RFC 6068)
// uses plain percent-encoding where "+" is a literal character, not a
// space — so "+" is swapped for "%20" after encoding to keep strict mail
// clients from showing literal plus signs in the subject/body.
func feedbackMailto() string {
	v := url.Values{}
	v.Set("subject", fmt.Sprintf("Redoubt feedback (%s)", appVersion))
	v.Set("body", fmt.Sprintf("Version: %s\nOS/Arch: %s/%s\n\n", appVersion, runtime.GOOS, runtime.GOARCH))
	query := strings.ReplaceAll(v.Encode(), "+", "%20")
	return "mailto:manifest.support@proton.me?" + query
}

// funcs supplies template helpers shared by both full pages and
// fragments. "none" is used by templates as {{template "..." none}} to
// pass an explicit nil for the "new item" form case — a bare `nil`
// literal can't be used as a template action's pipeline argument directly
// (Go's parser rejects it with "nil is not a command"), so a zero-arg
// function that returns nil is the standard workaround.
var funcs = template.FuncMap{
	"none":           func() any { return nil },
	"version":        func() string { return appVersion },
	"feedbackMailto": feedbackMailto,
}

func init() {
	base = template.Must(template.New("base").Funcs(funcs).ParseFS(templatesFS, "templates/layout.html"))

	for name, files := range pageFiles {
		clone := template.Must(base.Clone())
		pages[name] = template.Must(clone.ParseFS(templatesFS, files...))
	}

	frags = template.Must(template.New("frags").Funcs(funcs).ParseFS(templatesFS, fragmentFiles...))
}

// RenderPage renders a full page (layout + content) by page name.
func RenderPage(w io.Writer, name string, data any) error {
	t, ok := pages[name]
	if !ok {
		return fmt.Errorf("unknown page template %q", name)
	}
	return t.ExecuteTemplate(w, "layout", data)
}

// RenderFragment renders a single named template — an HTMX partial swap
// target — with no layout wrapper.
func RenderFragment(w io.Writer, name string, data any) error {
	return frags.ExecuteTemplate(w, name, data)
}
