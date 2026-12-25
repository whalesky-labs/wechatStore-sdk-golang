package wechatstore_test

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	store "github.com/whalesky-labs/wechatStore-sdk-golang"
	"github.com/whalesky-labs/wechatStore-sdk-golang/callback"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func fixture(f transport) *store.Client {
	return store.NewClient("app", "secret", store.WithHTTPClient(&http.Client{Transport: f}))
}
func reply(body string) *http.Response {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// Exercise the exported Go methods and the PHP-compatible lookup against the source manifest.
func TestCatalog(t *testing.T) {
	var manifest struct {
		APIs []struct {
			Name, Operation, Endpoint, Method, Category string
			Schemas                                     map[string][]map[string]string
		}
	}
	if err := json.Unmarshal(read(t, "resources/api-manifest.json"), &manifest); err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile(`(?m)^\| \[([\w.-]+)\]\(.*?\) \| \[(\w+)\.(\w+)\]`).FindAllStringSubmatch(string(read(t, "docs/api.md")), -1)
	methods := map[string][]string{}
	for _, row := range rows {
		methods[row[1]] = row[2:]
	}
	if len(manifest.APIs) != 308 || len(methods) != 308 {
		t.Fatalf("manifest %d, index %d", len(manifest.APIs), len(methods))
	}
	groups := map[string]string{}
	for _, entry := range manifest.APIs {
		t.Run(entry.Name, func(t *testing.T) {
			method, ok := methods[entry.Name]
			if !ok {
				t.Fatal("missing index entry")
			}
			group := method[0]
			if prev := groups[group]; prev != "" && prev != entry.Category {
				t.Fatal("mixed categories")
			}
			groups[group] = entry.Category
			token, fileField := "", ""
			for section, fields := range entry.Schemas {
				for _, f := range fields {
					if strings.HasPrefix(section, "查询参数") && f["参数名"] == "access_token" {
						token = "shop"
					}
					if f["类型"] == "formdata" || f["类型"] == "buffer" {
						fileField = f["参数名"]
					}
				}
			}
			calls := 0
			c := fixture(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != entry.Method || r.URL.Scheme+"://"+r.URL.Host+r.URL.Path != entry.Endpoint || r.URL.Query().Get("access_token") != token {
					t.Fatalf("bad route for %s", entry.Name)
				}
				if fileField != "" {
					file, _, err := r.FormFile(fileField)
					if err != nil {
						t.Fatal(err)
					}
					defer file.Close()
					data, err := io.ReadAll(file)
					if err != nil || string(data) != "file" {
						t.Fatal("file data")
					}
				} else if r.Method == "POST" {
					data, err := io.ReadAll(r.Body)
					if err != nil || !json.Valid(data) || r.Header.Get("Content-Type") != "application/json" {
						t.Fatal("invalid JSON request")
					}
				} else if r.Body != nil {
					t.Fatal("unexpected GET body")
				}
				return reply(`{"errcode":0,"errmsg":"ok"}`), nil
			})
			service := reflect.ValueOf(c).Elem().FieldByName(group)
			if !service.IsValid() || service.IsNil() {
				t.Fatal("missing service")
			}
			fn := service.MethodByName(method[1])
			if !fn.IsValid() {
				t.Fatal("missing method")
			}
			args := []reflect.Value{reflect.ValueOf(t.Context())}
			if token != "" {
				args = append(args, reflect.ValueOf(token))
			}
			params := reflect.New(fn.Type().In(len(args)).Elem())
			newFile := func() *store.File { return &store.File{Name: "part.bin", Reader: strings.NewReader("file")} }
			if fileField != "" {
				field := strings.ToUpper(fileField[:1]) + fileField[1:]
				params.Elem().FieldByName(field).Set(reflect.ValueOf(newFile()))
			}
			result := fn.Call(append(args, params))
			if !result[1].IsNil() || result[0].IsNil() {
				t.Fatal(result[1].Interface())
			}
			for _, name := range []string{entry.Name, entry.Operation} {
				raw := map[string]any{}
				if fileField != "" {
					raw[fileField] = newFile()
				}
				if _, err := c.Raw(t.Context(), name, token, raw); err != nil {
					t.Fatal(err)
				}
			}
			if calls != 3 {
				t.Fatalf("got %d requests", calls)
			}
		})
	}
	if len(groups) != 47 {
		t.Fatal(len(groups))
	}
}

func TestCallbackCatalog(t *testing.T) {
	var manifest struct{ Events []struct{ EventName string } }
	if err := json.Unmarshal(read(t, "resources/callback-manifest.json"), &manifest); err != nil {
		t.Fatal(err)
	}
	seen := map[reflect.Type]bool{}
	for _, entry := range manifest.Events {
		data, _ := json.Marshal(map[string]string{"Event": entry.EventName})
		message, err := callback.Parse(data)
		if err != nil || message.Event == nil || message.Name != entry.EventName {
			t.Fatal(entry.EventName, err)
		}
		seen[reflect.TypeOf(message.Event)] = true
	}
	if len(seen) != 43 {
		t.Fatal(len(seen))
	}
}
