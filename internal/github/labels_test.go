package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github-repository-settings/internal/settings"
)

func TestApplyLabelsCreatesMissingLabel(t *testing.T) {
	var created map[string]any
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method+" "+r.URL.Path)
		switch r.Method {
		case http.MethodGet:
			w.WriteHeader(http.StatusNotFound)
		case http.MethodPost:
			if err := json.NewDecoder(r.Body).Decode(&created); err != nil {
				t.Errorf("decode create request: %v", err)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"name":"feature","color":"1d76db","description":"New capability"}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()
	client := labelTestClient(t, server)
	description := "New capability"
	if err := client.Apply(context.Background(), settings.Settings{Labels: []settings.Label{{Name: "feature", Color: "1d76db", Description: &description}}}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(methods, []string{
		"GET /repos/acme/widget/labels/feature",
		"POST /repos/acme/widget/labels",
	}) {
		t.Fatalf("requests = %#v", methods)
	}
	if !reflect.DeepEqual(created, map[string]any{"name": "feature", "color": "1d76db", "description": "New capability"}) {
		t.Errorf("create body = %#v", created)
	}
}

func TestApplyLabelsUpdatesOnlyChangedValues(t *testing.T) {
	var updated map[string]any
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method+" "+r.URL.Path)
		switch r.Method {
		case http.MethodGet:
			_, _ = w.Write([]byte(`{"name":"bug","color":"000000","description":"Old description"}`))
		case http.MethodPatch:
			if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
				t.Errorf("decode update request: %v", err)
			}
			_, _ = w.Write([]byte(`{"name":"bug","color":"b60205","description":"Defect"}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()
	client := labelTestClient(t, server)
	description := "Defect"
	if err := client.applyLabels(context.Background(), []settings.Label{{Name: "bug", Color: "b60205", Description: &description}}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(methods, []string{
		"GET /repos/acme/widget/labels/bug",
		"PATCH /repos/acme/widget/labels/bug",
	}) {
		t.Fatalf("requests = %#v", methods)
	}
	if !reflect.DeepEqual(updated, map[string]any{"color": "b60205", "description": "Defect"}) {
		t.Errorf("update body = %#v", updated)
	}
}

func TestApplyLabelsCorrectsExistingNameCasing(t *testing.T) {
	var updated map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			_, _ = w.Write([]byte(`{"name":"Feature","color":"1d76db"}`))
		case http.MethodPatch:
			if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
				t.Errorf("decode update request: %v", err)
			}
			_, _ = w.Write([]byte(`{"name":"feature","color":"1d76db"}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()
	client := labelTestClient(t, server)
	if err := client.applyLabels(context.Background(), []settings.Label{{Name: "feature", Color: "1d76db"}}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(updated, map[string]any{"new_name": "feature"}) {
		t.Errorf("update body = %#v, want corrected label name", updated)
	}
}

func TestApplyLabelsLeavesMatchingLabelUnchanged(t *testing.T) {
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method+" "+r.URL.Path)
		if r.Method != http.MethodGet {
			t.Errorf("unexpected mutating request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		_, _ = w.Write([]byte(`{"name":"docs","color":"0075ca","description":"Documentation"}`))
	}))
	defer server.Close()
	client := labelTestClient(t, server)
	if err := client.applyLabels(context.Background(), []settings.Label{{Name: "docs", Color: "0075CA"}}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(methods, []string{"GET /repos/acme/widget/labels/docs"}) {
		t.Errorf("requests = %#v, want only the declared label read", methods)
	}
}

func TestApplyLabelsCanClearExistingDescription(t *testing.T) {
	var updated map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			_, _ = w.Write([]byte(`{"name":"bug","color":"b60205"}`))
		case http.MethodPatch:
			if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
				t.Errorf("decode update request: %v", err)
			}
			_, _ = w.Write([]byte(`{"name":"bug","color":"b60205","description":""}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()
	client := labelTestClient(t, server)
	description := ""
	if err := client.applyLabels(context.Background(), []settings.Label{{Name: "bug", Color: "b60205", Description: &description}}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(updated, map[string]any{"description": ""}) {
		t.Errorf("update body = %#v, want an explicit empty description", updated)
	}
}

func TestApplyLabelsDeletesOnlyExplicitlyAbsentLabel(t *testing.T) {
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method+" "+r.URL.Path)
		switch r.Method {
		case http.MethodGet:
			_, _ = w.Write([]byte(`{"name":"obsolete","color":"eeeeee"}`))
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()
	client := labelTestClient(t, server)
	if err := client.applyLabels(context.Background(), []settings.Label{{Name: "obsolete", State: "absent"}}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(methods, []string{
		"GET /repos/acme/widget/labels/obsolete",
		"DELETE /repos/acme/widget/labels/obsolete",
	}) {
		t.Errorf("requests = %#v", methods)
	}
}

func TestApplyLabelsIgnoresMissingLabelDeclaredAbsent(t *testing.T) {
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method+" "+r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := labelTestClient(t, server)
	if err := client.applyLabels(context.Background(), []settings.Label{{Name: "retired", State: "absent"}}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(methods, []string{"GET /repos/acme/widget/labels/retired"}) {
		t.Errorf("requests = %#v, want only a lookup for the absent label", methods)
	}
}

func labelTestClient(t *testing.T, server *httptest.Server) *Client {
	t.Helper()
	client, err := NewClient(server.URL, "test-token", "acme/widget", server.Client())
	if err != nil {
		t.Fatal(err)
	}
	return client
}
