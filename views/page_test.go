package views

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestParseFSReturnsErrorOnInvalidTemplate(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		"blog/index.tmpl": {
			Data: []byte("{{define"),
		},
	}

	if _, err := ParseFS("", fsys, "blog/index.tmpl"); err == nil {
		t.Fatalf("ParseFS expected to return an error for invalid template")
	}
	if _, err := ParseFS("", fsys); err == nil {
		t.Fatalf("ParseFS expected to return an error without patterns")
	}
}

func TestPageExecuteHandlesTemplateErrors(t *testing.T) {
	t.Parallel()

	tpl := template.Must(template.New("index.tmpl").Option("missingkey=error").Parse("Value: {{.Value}}"))
	page := Page{htmlTpl: tpl}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	page.Execute(rr, req, struct{}{})

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("Execute returned status %d, want %d", rr.Code, http.StatusInternalServerError)
	}

	body := rr.Body.String()
	if !strings.Contains(body, "There was an error executing the template.") {
		t.Fatalf("Execute rendered %q, want error message", body)
	}
}
