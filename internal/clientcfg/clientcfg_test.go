package clientcfg

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestStripJSONC(t *testing.T) {
	in := `{
  // comment
  "a": "http://x//y", /* block */
  "b": [1, 2,],
  "c": {"d": "\"q,}"},
},
`
	var v map[string]any
	if err := json.Unmarshal(StripJSONC([]byte(in)), &v); err != nil {
		t.Fatalf("%v\n%s", err, StripJSONC([]byte(in)))
	}
	if v["a"] != "http://x//y" {
		t.Errorf("a = %v", v["a"])
	}
	if v["c"].(map[string]any)["d"] != `"q,}` {
		t.Errorf("c.d = %v", v["c"])
	}
}

func TestConfigureOpencodeMerges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "opencode.json")
	orig := `{
  "lsp": true,
  "provider": {
    "goophy": {"name": "Mine", "models": {"nhn-large": {"name": "nhn-large:fast", "limit": {"context": 8000}}}},
    "other": {"name": "x"}
  },
}`
	if err := os.WriteFile(path, []byte(orig), 0o600); err != nil {
		t.Fatal(err)
	}
	o := Options{BaseURL: "http://localhost:1/v1", DefaultModel: "nhn-coder", Models: []Model{{ID: "nhn-large"}, {ID: "nhn-medium", ContextWindow: 1000}}}
	r, err := ConfigureOpencode(path, o)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Changed || r.Backup == "" {
		t.Fatalf("result %+v", r)
	}
	if b, _ := os.ReadFile(r.Backup); string(b) != orig {
		t.Error("backup does not hold the original")
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", fi.Mode().Perm())
	}
	var cfg map[string]any
	b, _ := os.ReadFile(path)
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg["lsp"] != true || cfg["autoupdate"] != false || cfg["share"] != "disabled" || cfg["model"] != "goophy/nhn-coder" {
		t.Errorf("top-level: %v", cfg)
	}
	if ep := cfg["enabled_providers"].([]any); len(ep) != 1 || ep[0] != "goophy" {
		t.Errorf("enabled_providers %v", ep)
	}
	prov := cfg["provider"].(map[string]any)
	if _, ok := prov["other"]; !ok {
		t.Error("other provider dropped")
	}
	g := prov["goophy"].(map[string]any)
	if g["name"] != "Mine" || g["options"].(map[string]any)["baseURL"] != "http://localhost:1/v1" {
		t.Errorf("goophy provider %v", g)
	}
	models := g["models"].(map[string]any)
	if models["nhn-large"].(map[string]any)["name"] != "nhn-large:fast" {
		t.Error("user model tweak overwritten")
	}
	for _, id := range []string{"nhn-coder", "nhn-medium"} {
		if _, ok := models[id]; !ok {
			t.Errorf("model %s missing", id)
		}
	}

	// A second run is a no-op.
	r, err = ConfigureOpencode(path, o)
	if err != nil || r.Changed {
		t.Errorf("second run: %+v %v", r, err)
	}
}

func TestConfigurePi(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"theme":"light","defaultModel":"x"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	rs, err := ConfigurePi(dir, Options{BaseURL: "http://localhost:9/v1/", DefaultModel: "nhn-coder"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) != 2 || rs[0].Backup != "" || rs[1].Backup == "" {
		t.Fatalf("results %+v", rs)
	}
	ext, _ := os.ReadFile(filepath.Join(dir, "extensions", "goophy.ts"))
	if strings.Contains(string(ext), "{{") || !strings.Contains(string(ext), `const BASE_URL = "http://localhost:9/v1";`) || !strings.Contains(string(ext), `const DEFAULT_MODEL = "nhn-coder";`) {
		t.Errorf("extension not rendered:\n%s", ext)
	}
	var s map[string]any
	b, _ := os.ReadFile(filepath.Join(dir, "settings.json"))
	_ = json.Unmarshal(b, &s)
	if s["theme"] != "light" || s["defaultProvider"] != "goophy" || s["defaultModel"] != "nhn-coder" || s["enableInstallTelemetry"] != false {
		t.Errorf("settings %v", s)
	}
}

func TestDryRunWritesNothing(t *testing.T) {
	dir := t.TempDir()
	rs, err := ConfigurePi(dir, Options{BaseURL: "http://l/v1", DefaultModel: "m", DryRun: true})
	if err != nil || !rs[0].Changed {
		t.Fatalf("%+v %v", rs, err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("dry run wrote %v", entries)
	}
}

func TestDiscoverModelsFiltersNonChat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"nhn-coder","max_model_len":262144},{"id":"bge-reranker"},{"id":"nomic-embed-text"},{"id":"text-embedding-3"}]}`))
	}))
	defer srv.Close()
	ms, err := DiscoverModels(context.Background(), srv.URL+"/v1")
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 1 || ms[0].ID != "nhn-coder" || ms[0].ContextWindow != 262144 {
		t.Errorf("%+v", ms)
	}
}

func TestBackupKeepsOriginal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"orig":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(path)
	if _, err := ConfigurePi(dir, Options{BaseURL: "http://l/v1", DefaultModel: "a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ConfigurePi(dir, Options{BaseURL: "http://l/v1", DefaultModel: "b"}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path + ".bak"); string(b) != `{"orig":1}` {
		t.Errorf("backup = %s", b)
	}
}

func TestOpencodeBackfillsLimits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "opencode.json")
	// First run while goophy is down: no limits known.
	if _, err := ConfigureOpencode(path, Options{BaseURL: "http://l/v1", DefaultModel: "nhn-coder"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ConfigureOpencode(path, Options{BaseURL: "http://l/v1", DefaultModel: "nhn-coder", Models: []Model{{ID: "nhn-coder", ContextWindow: 262144}}}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), `"context": 262144`) || !strings.Contains(string(b), `"output": 32768`) {
		t.Errorf("limit not backfilled:\n%s", b)
	}
}

func TestWritesThroughSymlink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "dotfiles.json")
	link := filepath.Join(dir, "opencode.json")
	if err := os.WriteFile(real, []byte(`{"lsp":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	if _, err := ConfigureOpencode(link, Options{BaseURL: "http://l/v1", DefaultModel: "m"}); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(link); fi.Mode()&os.ModeSymlink == 0 {
		t.Error("symlink replaced by a file")
	}
	if b, _ := os.ReadFile(real); !strings.Contains(string(b), `"model": "goophy/m"`) {
		t.Errorf("target not updated:\n%s", b)
	}
}

func TestRejectsNonObject(t *testing.T) {
	path := filepath.Join(t.TempDir(), "opencode.json")
	if err := os.WriteFile(path, []byte("null"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ConfigureOpencode(path, Options{BaseURL: "http://l/v1", DefaultModel: "m"}); err == nil {
		t.Error("want an error for a null config")
	}
}

func TestKeepsHTMLAndBigNumbers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "opencode.json")
	if err := os.WriteFile(path, []byte(`{"x":"a && b < c","n":9007199254740993}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ConfigureOpencode(path, Options{BaseURL: "http://l/v1", DefaultModel: "m"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), `"a && b < c"`) || !strings.Contains(string(b), "9007199254740993") {
		t.Errorf("rewritten lossy:\n%s", b)
	}
}

func TestReportsChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "opencode.json")
	if err := os.WriteFile(path, []byte(`{"model":"anthropic/x","share":"disabled","provider":{"goophy":{"models":{"nhn-coder":{}}}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := ConfigureOpencode(path, Options{BaseURL: "http://l/v1", DefaultModel: "nhn-coder", Models: []Model{{ID: "nhn-coder"}, {ID: "nhn-large"}}, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Change{}
	for _, c := range r.Changes {
		got[c.Key] = c
	}
	if c := got["model"]; c.Old != `"anthropic/x"` || c.New != `"goophy/nhn-coder"` {
		t.Errorf("model change %+v", c)
	}
	if _, ok := got["share"]; ok {
		t.Error("unchanged share reported")
	}
	if c := got["autoupdate"]; c.Old != "" || c.New != "false" {
		t.Errorf("autoupdate change %+v", c)
	}
	if len(r.AddedModels) != 1 || r.AddedModels[0] != "nhn-large" {
		t.Errorf("added %v", r.AddedModels)
	}
}

func TestWarnings(t *testing.T) {
	root := t.TempDir()
	global := filepath.Join(root, "opencode", "opencode.json")
	agent := filepath.Join(root, "agent")
	for _, d := range []string{filepath.Dir(global), agent} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(p, s string) {
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(filepath.Dir(global), "config.json"), `{"theme":"x"}`) // sets nothing relevant
	write(filepath.Join(filepath.Dir(global), "opencode.jsonc"), `{"model":"openai/x", // c
}`)
	write(filepath.Join(agent, "models.json"), `{"providers":{"goophy":{}}}`)
	for _, e := range []string{"OPENCODE_CONFIG", "OPENCODE_CONFIG_CONTENT", "OPENCODE_CONFIG_DIR"} {
		t.Setenv(e, "")
	}

	ow := OpencodeWarnings(global)
	if len(ow) != 1 || !strings.Contains(ow[0], "opencode.jsonc") || !strings.Contains(ow[0], "model") {
		t.Errorf("opencode warnings %q", ow)
	}
	t.Setenv("OPENCODE_CONFIG", "/x.json")
	if ow := OpencodeWarnings(global); len(ow) != 2 {
		t.Errorf("with OPENCODE_CONFIG: %q", ow)
	}
	if pw := PiWarnings(agent); len(pw) != 1 || !strings.Contains(pw[0], "models.json") {
		t.Errorf("pi warnings %q", pw)
	}
}

func TestSnippetsMatchWhatIsWritten(t *testing.T) {
	o := Options{BaseURL: "http://localhost:22434/v1", DefaultModel: "nhn-coder"}
	path := filepath.Join(t.TempDir(), "opencode.json")
	if _, err := ConfigureOpencode(path, o); err != nil {
		t.Fatal(err)
	}
	written, _ := os.ReadFile(path)
	if string(written) != string(OpencodeSnippet(o)) {
		t.Errorf("snippet differs from a fresh config:\n%s\nvs\n%s", OpencodeSnippet(o), written)
	}
	var v map[string]any
	if err := json.Unmarshal(PiSettingsSnippet(o), &v); err != nil || v["defaultModel"] != "nhn-coder" {
		t.Errorf("pi snippet %s (%v)", PiSettingsSnippet(o), err)
	}
}

func TestDiscoverModelsPrefersModelsDev(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case ModelsDevPath:
			_, _ = w.Write([]byte(`{"pair":{"id":"pair","models":{
				"nhn-coder":{"id":"nhn-coder","name":"Qwen3.8 27B","reasoning":true,"reasoning_options":[{"type":"effort","values":["low","medium","high"]}],"tool_call":true,"attachment":true,"limit":{"context":262144,"output":32768}},
				"nhn-large":{"id":"nhn-large","name":"nhn-large","reasoning":true,"reasoning_options":[{"type":"toggle"},{"type":"effort","values":["low","high","","high","xhigh"]}],"limit":{"context":131072,"output":32768}},
				"nhn-small":{"id":"nhn-small","reasoning":false,"reasoning_options":[{"type":"effort","values":["low"]}],"limit":{"context":8192}},
				"bge-reranker":{"id":"bge-reranker","limit":{"context":512,"output":128}}}}}`))
		case "/v1/models":
			t.Error("fell back to /v1/models")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	ms, err := DiscoverModels(context.Background(), srv.URL+"/v1")
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 3 || ms[0].ID != "nhn-coder" || ms[1].ID != "nhn-large" || ms[2].ID != "nhn-small" {
		t.Fatalf("%+v", ms)
	}
	c := ms[0]
	if c.ContextWindow != 262144 || c.Info == nil || c.Info.Name != "Qwen3.8 27B" || !c.Info.ToolCall || !slices.Equal(c.Info.Efforts, []string{"low", "medium", "high"}) || !c.Info.Attachment || c.Info.Output != 32768 {
		t.Errorf("nhn-coder = %+v %+v", c, c.Info)
	}
	// The gateway's list as given, less blanks and repeats.
	if got := ms[1].Info.Efforts; !slices.Equal(got, []string{"low", "high", "xhigh"}) {
		t.Errorf("nhn-large efforts = %v", got)
	}
	// Efforts listed for a model that does not reason are not claimed.
	if got := ms[2].Info.Efforts; got != nil {
		t.Errorf("nhn-small efforts = %v", got)
	}
}

// A stalled models.dev list must not eat the time /v1/models needs.
func TestDiscoverModelsFallsBackWhenModelsDevStalls(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case ModelsDevPath:
			select {
			case <-release:
			case <-r.Context().Done():
			}
		case "/v1/models":
			_, _ = w.Write([]byte(`{"data":[{"id":"nhn-coder","max_model_len":262144}]}`))
		}
	}))
	defer srv.Close()
	defer close(release)
	ms, err := DiscoverModels(context.Background(), srv.URL+"/v1")
	if err != nil || len(ms) != 1 || ms[0].ID != "nhn-coder" {
		t.Errorf("%+v %v", ms, err)
	}
}

// A goophy in front of something other than the gateway, or with an API_KEY
// that is not a login, gets no models.dev list: /v1/models still works.
func TestDiscoverModelsFallsBackToV1(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case ModelsDevPath:
			http.Error(w, "forbidden", http.StatusForbidden)
		case "/v1/models":
			_, _ = w.Write([]byte(`{"data":[{"id":"nhn-coder","max_model_len":262144}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	ms, err := DiscoverModels(context.Background(), srv.URL+"/v1")
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 1 || ms[0].ID != "nhn-coder" || ms[0].Info != nil {
		t.Errorf("%+v", ms)
	}
}

func TestOpencodeGetsCapabilities(t *testing.T) {
	path := filepath.Join(t.TempDir(), "opencode.json")
	// The user turned tool calls and images off for nhn-large and set its
	// limit; goophy must not undo any of it.
	if err := os.WriteFile(path, []byte(`{"provider":{"goophy":{"models":{"nhn-large":{"name":"mine","tool_call":false,"attachment":false,"limit":{"context":1000,"output":10}}}}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	coder := Model{ID: "nhn-coder", ContextWindow: 262144, Info: &ModelInfo{Name: "Qwen3.8 27B", Output: 16384, ToolCall: true, Attachment: true, Efforts: []string{"low", "high", "xhigh"}}}
	large := Model{ID: "nhn-large", ContextWindow: 131072, Info: &ModelInfo{Name: "Large", Output: 999, ToolCall: true, Attachment: true}}
	// Not probed yet: nothing is known, so nothing is claimed.
	medium := Model{ID: "nhn-medium", ContextWindow: 65536, Info: &ModelInfo{}}
	if _, err := ConfigureOpencode(path, Options{BaseURL: "http://l/v1", DefaultModel: "nhn-coder", Models: []Model{coder, large, medium}}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	var cfg struct {
		Provider map[string]struct {
			Models map[string]map[string]any `json:"models"`
		} `json:"provider"`
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	ms := cfg.Provider["goophy"].Models
	c := ms["nhn-coder"]
	if c["name"] != "Qwen3.8 27B" || c["tool_call"] != true || c["reasoning"] != true || c["attachment"] != true {
		t.Errorf("nhn-coder = %v", c)
	}
	// Exactly the gateway's efforts, so opencode offers no "medium".
	if v, _ := json.Marshal(c["variants"]); string(v) != `{"high":{"reasoningEffort":"high"},"low":{"reasoningEffort":"low"},"xhigh":{"reasoningEffort":"xhigh"}}` {
		t.Errorf("nhn-coder variants = %s", v)
	}
	if l, _ := c["limit"].(map[string]any); l["output"] != float64(16384) {
		t.Errorf("nhn-coder limit = %v", c["limit"])
	}
	if l := ms["nhn-large"]; l["name"] != "mine" || l["tool_call"] != false || l["attachment"] != false || l["modalities"] != nil {
		t.Errorf("nhn-large = %v", l)
	} else if lim, _ := l["limit"].(map[string]any); lim["context"] != float64(1000) || lim["output"] != float64(10) {
		t.Errorf("nhn-large limit = %v", l["limit"])
	}
	m := ms["nhn-medium"]
	for _, k := range []string{"tool_call", "reasoning", "variants", "attachment", "modalities"} {
		if _, has := m[k]; has {
			t.Errorf("nhn-medium got %s: %v", k, m)
		}
	}
}

// An upstream that answers every path with its web app, or lists only
// embedding models, falls back to /v1/models too.
func TestDiscoverModelsFallsBackOnOtherAnswers(t *testing.T) {
	for name, body := range map[string]string{
		"html":      `<!doctype html><html></html>`,
		"other":     `{"detail":"Not Found"}`,
		"embedding": `{"pair":{"models":{"nomic-embed-text":{"id":"nomic-embed-text"}}}}`,
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/v1/models" {
				_, _ = w.Write([]byte(`{"data":[{"id":"nhn-coder"}]}`))
				return
			}
			_, _ = w.Write([]byte(body))
		}))
		ms, err := DiscoverModels(context.Background(), srv.URL+"/v1")
		srv.Close()
		if err != nil || len(ms) != 1 || ms[0].Info != nil {
			t.Errorf("%s: %+v %v", name, ms, err)
		}
	}
}
