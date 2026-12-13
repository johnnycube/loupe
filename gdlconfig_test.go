package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/johnnycube/loupe/internal/repo"
)

// postTo calls a handler with a JSON body built from v.
func postTo(t *testing.T, h http.HandlerFunc, v any) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	h(rr, httptest.NewRequestWithContext(t.Context(), "POST", "/", strings.NewReader(string(b))))
	return rr
}

// refusedConfigs are configs that must never reach gallery-dl from the web,
// each with the part of the key the message has to name.
var refusedConfigs = map[string]struct{ body, names string }{
	"filter expression":          {`{"extractor":{"image-filter":"True"}}`, "image-filter"},
	"filter on a site":           {`{"extractor":{"pixiv":{"post-filter":"True"}}}`, "pixiv.post-filter"},
	"filter on a subcategory":    {`{"extractor":{"pixiv":{"user":{"chapter-filter":"True"}}}}`, "pixiv.user"},
	"option at the root":         {`{"image-filter":"True"}`, "image-filter"},
	"harmless option at root":    {`{"username":"u"}`, "username"},
	"keyword expressions":        {`{"extractor":{"keywords-eval":true,"keywords":{"a":"b"}}}`, "keywords"},
	"postprocessor list":         {`{"extractor":{"postprocessors":[{"name":"exec"}]}}`, "postprocessors"},
	"postprocessor object":       {`{"extractor":{"pixiv":{"postprocessors":{"username":"x"}}}}`, "pixiv.postprocessors"},
	"postprocessor at the root":  {`{"postprocessor":{"x":{"name":"exec"}}}`, "postprocessor"},
	"module folder":              {`{"extractor":{"module-sources":["/tmp"]}}`, "module-sources"},
	"python file":                {`{"globals":"/tmp/x.py"}`, "globals"},
	"further config files":       {`{"subconfigs":["/tmp/x.json"]}`, "subconfigs"},
	"environment":                {`{"environment":{"A":"b"}}`, "environment"},
	"cache file":                 {`{"cache":{"file":"/tmp/x"}}`, "cache"},
	"log file":                   {`{"output":{"logfile":"/tmp/x"}}`, "output"},
	"downloader":                 {`{"downloader":{"part-directory":"/tmp"}}`, "downloader"},
	"yt-dlp module":              {`{"extractor":{"ytdl":{"module":"x"}}}`, "ytdl"},
	"yt-dlp arguments":           {`{"extractor":{"ytdl":{"cmdline-args":"--exec x"}}}`, "ytdl"},
	"yt-dlp config":              {`{"extractor":{"ytdl":{"config-file":"/tmp/x"}}}`, "ytdl"},
	"yt-dlp raw options":         {`{"extractor":{"ytdl":{"raw-options":{"username":"x"}}}}`, "ytdl"},
	"cookies file":               {`{"extractor":{"pixiv":{"cookies":"/etc/passwd"}}}`, "pixiv.cookies"},
	"cookies from a browser":     {`{"extractor":{"cookies":["firefox"]}}`, "cookies"},
	"cookies written back":       {`{"extractor":{"cookies-update":"/tmp/x"}}`, "cookies-update"},
	"cookie that is no string":   {`{"extractor":{"cookies":{"a":["b"]}}}`, "cookies"},
	"archive":                    {`{"extractor":{"archive":"/tmp/x"}}`, "archive"},
	"netrc":                      {`{"extractor":{"netrc":true}}`, "netrc"},
	"saved pages":                {`{"extractor":{"write-pages":"all"}}`, "write-pages"},
	"file name format":           {`{"extractor":{"filename":"x"}}`, "filename"},
	"folder format":              {`{"extractor":{"directory":["x"]}}`, "directory"},
	"follow format":              {`{"extractor":{"follow":"x"}}`, "follow"},
	"user agent from a program":  {`{"extractor":{"user-agent":"@sh"}}`, "user-agent"},
	"user agent from a browser":  {`{"extractor":{"user-agent":"browser"}}`, "user-agent"},
	"tag list from a file":       {`{"extractor":{"blacklist-tags":"/etc/passwd"}}`, "blacklist-tags"},
	"control character":          {`{"extractor":{"username":"\fE 1"}}`, "username"},
	"control character in a key": {`{"extractor":{"cookies":{"\fE 1":"x"}}}`, "cookies"},
	"format string for a word":   {`{"extractor":{"pixiv":{"metadata":"{x}"}}}`, "pixiv.metadata"},
	"other server for a site":    {`{"extractor":{"moebooru":{"x":{"root":"https://x.example"}}}}`, "moebooru.x"},
	"certificate check off":      {`{"extractor":{"verify":false}}`, "verify"},
	"unknown option":             {`{"extractor":{"no-such-option":1}}`, "no-such-option"},
	"yt-dlp switched on":         {`{"extractor":{"ytdl":{"enabled":true}}}`, "ytdl"},
	"every page of the web":      {`{"extractor":{"generic":{"enabled":true}}}`, "generic"},
	"object for a plain option":  {`{"extractor":{"username":{"password":"x"}}}`, "username"},
	"unknown site":               {`{"extractor":{"a":{"username":"x"}}}`, "extractor.a"},
	"object as false":            {`{"extractor":{"verify":{}}}`, "verify"},
	"object as true":             {`{"extractor":{"write-pages":{"limit":1}}}`, "write-pages"},
	"object as false on a site":  {`{"extractor":{"twitter":{"verify":{}}}}`, "twitter.verify"},
	"object read key by key":     {`{"extractor":{"bunkr":{"tlds":{"limit":1}}}}`, "bunkr.tlds"},
	"object as an expression":    {`{"extractor":{"image-filter":{"a.b":{}}}}`, "image-filter"},
	"kind of page":               {`{"extractor":{"deviantart":{"gallery":{"image-range":"1-5"}}}}`, "deviantart.gallery"},
	"proxy":                      {`{"extractor":{"proxy":"http://h:1"}}`, "proxy"},
	"proxy per scheme":           {`{"extractor":{"pixiv":{"proxy":{"http":"http://h:1"}}}}`, "pixiv.proxy"},
	"proxies of the server off":  {`{"extractor":{"proxy-env":false}}`, "proxy-env"},
	"header Host":                {`{"extractor":{"headers":{"Host":"x"}}}`, "headers"},
	"header hOST on a site":      {`{"extractor":{"pixiv":{"headers":{"hOST":"x"}}}}`, "pixiv.headers"},
	"header Host with a blank":   {`{"extractor":{"headers":{"Host ":"x"}}}`, "headers"},
	"header Cookie":              {`{"extractor":{"headers":{"cookie":"x"}}}`, "headers"},
	"header Authorization":       {`{"extractor":{"headers":{"Authorization":"x"}}}`, "headers"},
	"header of a proxy":          {`{"extractor":{"headers":{"X-Forwarded-Host":"x"}}}`, "headers"},
	"header after a good one":    {`{"extractor":{"headers":{"Accept":"x","Transfer-Encoding":"x"}}}`, "headers"},
	"last duplicate":             {`{"extractor":{"username":"a"},"extractor":{"image-filter":"True"}}`, "image-filter"},
	"number out of range":        {`{"extractor":{"timeout":1e999}}`, "timeout"},
	"extractor is no object":     {`{"extractor":[]}`, "extractor"},
	"list":                       {`[{"extractor":{}}]`, "object"},
	"null":                       {`null`, "object"},
	"second document":            {`{"extractor":{}} {"extractor":{"image-filter":"True"}}`, "JSON"},
}

func TestRefusedConfigNeverStaged(t *testing.T) {
	// The store is filled directly: what is already in a database, or arrives by
	// `loupe import`, has never passed the check on saving.
	for name, tc := range refusedConfigs {
		t.Run(name, func(t *testing.T) {
			newStore()
			if err := store.InsertConfig(bg, &repo.Config{ID: "c1", Name: "c", ConfigJSON: tc.body, AddedAt: now()}); err != nil {
				t.Fatal(err)
			}
			for where, args := range map[string][3]string{"inline": {"", tc.body, ""}, "shared": {"", "", "c1"}} {
				pre, cleanup, msg := buildConfigArgs(args[0], args[1], args[2])
				staged := readStagedConfigs(t, pre)
				cleanup()
				if msg == "" || len(staged) != 0 {
					t.Errorf("%s config reached gallery-dl: %v", where, staged)
				} else if !strings.Contains(msg, tc.names) {
					t.Errorf("%s config: message does not name %q: %s", where, tc.names, msg)
				}
			}
		})
	}
}

func TestRefusedConfigNotSaved(t *testing.T) {
	for name, tc := range refusedConfigs {
		t.Run(name, func(t *testing.T) {
			newStore()
			addSource("A", "Alpha", "http://a")
			if err := store.InsertConfig(bg, &repo.Config{ID: "c1", Name: "c", ConfigJSON: `{}`, AddedAt: now()}); err != nil {
				t.Fatal(err)
			}
			for where, rr := range map[string]*httptest.ResponseRecorder{
				"new source":    postTo(t, handleSources, map[string]string{"url": "http://x/g", "configJson": tc.body}),
				"source update": postTo(t, handleSourceUpdate, map[string]string{"id": "A", "configJson": tc.body}),
				"new config":    postTo(t, handleConfigs, map[string]string{"name": "n", "configJson": tc.body}),
				"config update": postTo(t, handleConfigUpdate, map[string]string{"id": "c1", "configJson": tc.body}),
			} {
				if rr.Code != 400 || !strings.Contains(rr.Body.String(), tc.names) {
					t.Errorf("%s: want 400 naming %q, got %d %s", where, tc.names, rr.Code, rr.Body.String())
				}
			}
			if sourceCount() != 1 || getSource("A").ConfigJSON != "" {
				t.Error("refused config was stored")
			}
		})
	}
}

func TestOrdinaryConfigReachesGalleryDL(t *testing.T) {
	newStore()
	for name, body := range map[string]string{
		"empty object": `{}`,
		"credentials": `{"extractor":{"rule34":{"api-key":"k&y","user-id":42},"pixiv":{"refresh-token":"t"},
			"flickr":{"api-key":"a","api-secret":"b"},"iwara":{"username":"u","password":"p=ä/<>"}}}`,
		"cookies":          `{"extractor":{"twitter":{"cookies":{"auth_token":"a/b+c==","ct0":"x"}}}}`,
		"connection":       `{"extractor":{"user-agent":"Mozilla/5.0 (X11)","headers":{"Accept-Language":"de","sec-ch-ua-platform":"x","X-Requested-With":"y"},"timeout":30,"retries":2,"retry-codes":[429,"500-599"],"sleep-request":"1.0-2.5"}}`,
		"header preset":    `{"extractor":{"headers":"firefox"}}`,
		"ranges":           `{"extractor":{"pixiv":{"image-range":"1-20","chapter-range":[1,"5-"]}}}`,
		"site options":     `{"extractor":{"deviantart":{"include":["gallery","scraps"],"mature":true,"original":false},"instagram":{"videos":"merged"},"tumblr":{"posts":"photo,video"}}}`,
		"tag list":         `{"extractor":{"blacklist-tags":["a b","-c_(d)"]}}`,
		"former site name": `{"extractor":{"kemonoparty":{"username":"u"}}}`,
		"null":             `{"extractor":{"browser":null}}`,
	} {
		if msg := validateConfigJSON(body); msg != "" {
			t.Errorf("%s: refused on saving: %s", name, msg)
		}
		pre, cleanup, msg := buildConfigArgs("", body, "")
		staged := readStagedConfigs(t, pre)
		cleanup()
		if msg != "" || len(staged) != 1 {
			t.Errorf("%s: not staged: %q %v", name, msg, staged)
			continue
		}
		var want, got any
		if json.Unmarshal([]byte(body), &want) != nil || json.Unmarshal([]byte(staged[0]), &got) != nil {
			t.Fatalf("%s: not JSON", name)
		}
		w, _ := json.Marshal(want)
		g, _ := json.Marshal(got)
		if string(w) != string(g) {
			t.Errorf("%s: staged %s, want %s", name, g, w)
		}
	}
}

func TestStagedConfigIsReencoded(t *testing.T) {
	// gallery-dl must see the value that was checked, not text another parser
	// could read differently: one member per key, and no comment members.
	newStore()
	pre, cleanup, msg := buildConfigArgs("", `{"//":"note","extractor":{"username":"first","username":"second","#":"note"}}`, "")
	defer cleanup()
	staged := readStagedConfigs(t, pre)
	if msg != "" || len(staged) != 1 || staged[0] != `{"extractor":{"username":"second"}}` {
		t.Errorf("got %q %v", msg, staged)
	}
}

func TestAllowCommandsFromWeb(t *testing.T) {
	newStore()
	body := `{"extractor":{"image-filter":"True"}}`
	for value, warning := range map[string]string{
		"true": "can run commands", "yes": "stay limited", "maybe": "stay limited", "0": "", "": "",
	} {
		t.Setenv("LOUPE_ALLOW_COMMANDS_FROM_WEB", value)
		if got := allowCommandsNotice(); !strings.Contains(got, warning) || (got == "") != (warning == "") {
			t.Errorf("value %q: printed %q at start", value, got)
		}
	}
	for value, allowed := range map[string]bool{"true": true, "1": true, "false": false, "0": false, "maybe": false, "": false} {
		t.Setenv("LOUPE_ALLOW_COMMANDS_FROM_WEB", value)
		_, cleanup, msg := buildConfigArgs("", body, "")
		cleanup()
		if (msg == "") != allowed || (validateConfigJSON(body) == "") != allowed {
			t.Errorf("value %q: allowed should be %v, got %q", value, allowed, msg)
		}
	}
}

// configDir points loupe at a fresh folder for gallery-dl config files holding
// site.json, and returns its path.
func configDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "conf")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "site.json"), []byte(`{"extractor":{"image-filter":"True"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LOUPE_CONFIG_DIR", dir)
	return dir
}

func TestConfigFileInsideFolder(t *testing.T) {
	newStore()
	dir := configDir(t)
	want := filepath.Join(dir, "site.json")
	// The operator may link to a file elsewhere; Kubernetes mounts do.
	elsewhere := filepath.Join(t.TempDir(), "real.json")
	if err := os.WriteFile(elsewhere, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(elsewhere, link); err != nil {
		t.Fatal(err)
	}
	for in, path := range map[string]string{want: want, "site.json": want, dir + "/./x/../site.json": want, link: link} {
		pre, cleanup, msg := buildConfigArgs(in, "", "")
		cleanup()
		if msg != "" || len(pre) != 2 || pre[1] != path {
			t.Errorf("%q: got %v %q, want %q", in, pre, msg, path)
		}
	}
}

func TestConfigFileDefaultFolder(t *testing.T) {
	newStore()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("LOUPE_CONFIG_DIR", "")
	dir := filepath.Join(home, ".config", "gallery-dl")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "booru.conf")
	if err := os.WriteFile(want, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	pre, cleanup, msg := buildConfigArgs("~/.config/gallery-dl/booru.conf", "", "")
	cleanup()
	if msg != "" || len(pre) != 2 || pre[1] != want {
		t.Errorf("got %v %q", pre, msg)
	}
}

func TestConfigFileOutsideFolderRefused(t *testing.T) {
	newStore()
	dir := configDir(t)
	if err := os.WriteFile(filepath.Join(dir, "$HOME.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "x.json")
	if err := os.WriteFile(outside, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(dir), "conf-2.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	msgs := map[string]bool{}
	for _, in := range []string{
		outside, dir + "/../conf-2.json", dir + "-2.json", "../conf-2.json", "/dev/zero", "/dev/stdin",
		"/proc/self/environ", "/etc/passwd", "/no/such/file", dir, dir + "/none.json", "$HOME.json", "${HOME}.json",
	} {
		pre, cleanup, msg := buildConfigArgs(in, "", "")
		cleanup()
		if msg == "" || len(pre) != 0 {
			t.Errorf("%q was handed to gallery-dl: %v", in, pre)
		}
		msgs[msg] = true
	}
	// One text for every case: the answer must not tell which files exist.
	if len(msgs) != 1 {
		t.Errorf("messages differ: %v", msgs)
	}
}

func TestSourceURLMustBeHTTP(t *testing.T) {
	ran := filepath.Join(t.TempDir(), "ran")
	fake := filepath.Join(t.TempDir(), "gdl")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\ntouch '"+ran+"'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	old := cfg.GDL
	cfg.GDL = fake
	defer func() { cfg.GDL = old }()

	for _, u := range []string{
		"--version", "-v", "http", "https:", "httpfoo", "http-x://h/", "http:relative", "http://", "https:///x",
		"file:///etc/passwd", "ytdl:http://x/", "http://a\n--version",
		"http://www.pinterest.com.evil.example/a/b/", "https://pinterest.evil.example/a/b/", "http://WWW.Pinterest.zz:80/a/b/",
		"http://u@www.pinterest.com.evil.example/a/b/",
		// The end of the host is not the same for everybody.
		"http://h.example#.reactor.cc/tag/x", "http://h.example?.reactor.cc/tag/x", "http://h.example\\.reactor.cc/tag/x",
		"http://h.example#", "http://h.example?a=b", "http://h.example:80@reactor.cc/tag/x", "http://u:p@reactor.cc/tag/x",
		"http://h.example;.reactor.cc/tag/x", "http://h.example%23.reactor.cc/tag/x", "http://h.example\t.reactor.cc/tag/x",
		"http://h.example/a\\b", "http://h.example/a\nb", "http://h.example:/", "http://h.example:x/", "http://[::1]/",
		"http://h..example/", "http://.example/", "http://h.example./", "http://a_b.pinterest.com.evil.example/",
		"http://pinterest\u3002com/a/b/", "http://p\uff49nterest.com/a/b/", "http://\u212aemono.cr/", "http\u017f://h.example/", "http://b\u00fccher.example/",
	} {
		newStore()
		addSource("A", "Alpha", "http://a/")
		if rr := postTo(t, handleSources, map[string]string{"url": u}); rr.Code != 400 {
			t.Errorf("new source %q: want 400, got %d", u, rr.Code)
		}
		if rr := postTo(t, handleSourceUpdate, map[string]string{"id": "A", "url": u}); rr.Code != 400 || getSource("A").URL != "http://a/" {
			t.Errorf("update to %q: want 400 and no change, got %d %q", u, rr.Code, getSource("A").URL)
		}
		// Already stored, or imported.
		addSource("B", "Beta", u)
		pollSourceSnapshot("B", u, "Beta", "", "", "")
		pollSourceFull("B", u, "Beta", "", "", "")
		if getSource("B").LastError == "" {
			t.Errorf("stored %q: no error at the source", u)
		}
		if _, err := os.Stat(ran); err == nil {
			t.Fatalf("stored %q reached gallery-dl", u)
		}
	}
	for _, u := range []string{
		"HTTPS://x.example/a b?c=d#e", "http://nas:8080/x", "http://nas_1:8080/x", "http://192.0.2.1/x", "https://x.example", "https://xn--bcher-kva.example/", "https://www.pinterest.com/a/b/", "https://de.pinterest.com/a/b/", "https://pinterest.co.uk/a/b/",
		"https://x.example/pinterest.zz/",
	} {
		newStore()
		if rr := postTo(t, handleSources, map[string]string{"url": u}); rr.Code != 200 {
			t.Errorf("ordinary address %q refused: %d %s", u, rr.Code, rr.Body.String())
		}
	}
}

// The text gallery-dl gets is put together from what was checked.
func TestSourceURLIsRewritten(t *testing.T) {
	got := filepath.Join(t.TempDir(), "args")
	fake := filepath.Join(t.TempDir(), "gdl")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nfor a; do :; done\nprintf %s \"$a\" >'"+got+"'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	old := cfg.GDL
	cfg.GDL = fake
	defer func() { cfg.GDL = old }()
	for in, want := range map[string]string{
		"HTTPS://WWW.X.Example/A b?c=ü&d=%C3%BC#e\"": "https://www.x.example/A%20b?c=%C3%BC&d=%C3%BC#e%22",
		"http://NAS:8080/a%2Fb/../c?x[]=1|2":         "http://nas:8080/a%2Fb/../c?x[]=1|2",
		"https://x.example":                          "https://x.example",
	} {
		for what, poll := range map[string]func(){
			"poll": func() { pollSourceSnapshot("A", in, "Alpha", "", "", "") },
			"scan": func() { pollSourceFull("A", in, "Alpha", "", "", "") },
		} {
			newStore()
			addSource("A", "Alpha", in)
			poll()
			if b, _ := os.ReadFile(got); string(b) != want {
				t.Errorf("%s of %q: gallery-dl got %q, want %q", what, in, b, want)
			}
		}
		if again, msg := checkedSourceURL(want); again != want || msg != "" {
			t.Errorf("%q becomes %q (%s) the second time", want, again, msg)
		}
	}
}

// A login at Bluesky must not go to the server of the account in the address.
func TestFixedOptionsOnEveryRun(t *testing.T) {
	pre, _, cleanup, msg := pollArgs("https://bsky.app/profile/a.example/likes", "", `{"extractor":{"bluesky":{"reposts":true}}}`, "")
	defer cleanup()
	args := strings.Join(pre, " ")
	if msg != "" || !strings.Contains(args, "bluesky.likes.endpoint=getActorLikes") || !strings.Contains(args, "bluesky.cookies=null") || !strings.Contains(args, "-c ") {
		t.Errorf("arguments %q, message %q", args, msg)
	}
}

func TestSiteNames(t *testing.T) {
	for host, ok := range map[string]bool{
		"bunkr.cr": true, "app.bunkr.si": true, "bunkrr.su": true, "bunkrrrr.cr": false, "bunkrr.cr": false, "bunkr.org": false, "bunkr.example": false,
		"xhamster.com": true, "de.xhamster.desi": true, "xhamster.porncache.net": true, "xhamster9.com": false, "x.xhamster2.one": false,
		"www.hiperdex.com": true, "hiperdex9.com": false, "hipertoon.com": false, "1sthiperdex.com": false, "hiperdex.top": false,
		"mangapark.net": true, "mpark.to": true, "comicpark.com": false, "mangapark.example": false,
		"fapreactor.com": true, "fapreactor-com": false, "www.fapreactorxcom": false, "fapreactor": false,
		"imgdrive.net": true, "imgdrive.com": false, "www.pinterest.com": true, "pinterest.example": false,
		"pinterest.com.example": false, "notpinterest.example": true, "anime.reactor.cc": true,
	} {
		if _, msg := checkedSourceURL("https://" + host + "/a/x"); (msg == "") != ok {
			t.Errorf("%s: accepted %t, message %q", host, msg == "", msg)
		}
	}
	for _, site := range siteHosts {
		for _, name := range strings.Fields(site.names) {
			if !site.looksLike.MatchString(name) {
				t.Errorf("%s is in the table of another site", name)
			}
		}
	}
}

func TestGuardRejectsNullOrigin(t *testing.T) {
	ran := false
	h := guard(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { ran = true }))
	r := httptest.NewRequestWithContext(t.Context(), "POST", "http://localhost:8787/api/vote", stringReader(`{}`))
	r.Header.Set("Origin", "null")
	r.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, r)
	if rr.Code != 403 || ran {
		t.Errorf("POST from an opaque origin should be 403, got %d", rr.Code)
	}
}

func TestGuardForbidsFraming(t *testing.T) {
	h := guard(staticHandler())
	for _, host := range []string{"localhost", "evil.example.com"} {
		r := httptest.NewRequestWithContext(t.Context(), "GET", "http://placeholder/", nil)
		r.Host = host
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, r)
		if got := rr.Header().Get("X-Frame-Options"); got != "DENY" {
			t.Errorf("%s: X-Frame-Options = %q", host, got)
		}
		if got := rr.Header().Get("Content-Security-Policy"); got != "frame-ancestors 'none'" {
			t.Errorf("%s: Content-Security-Policy = %q", host, got)
		}
	}
}

func TestZipOnlyFromLoupeItself(t *testing.T) {
	fetched := 0
	media := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fetched++
		_, _ = w.Write([]byte("x"))
	}))
	defer media.Close()
	newStore()
	addSource("A", "Alpha", "http://a")
	if _, err := store.InsertItemIfNew(bg, &Item{ID: "i", SourceID: "A", ImageKey: "1", URL: media.URL + "/1.jpg", Status: "good", AddedAt: now()}); err != nil {
		t.Fatal(err)
	}
	for site, want := range map[string]int{"cross-site": 403, "same-site": 403, "same-origin": 200, "none": 200, "": 200} {
		fetched = 0
		r := httptest.NewRequestWithContext(t.Context(), "GET", "/api/selects.zip", nil)
		if site != "" {
			r.Header.Set("Sec-Fetch-Site", site)
		}
		rr := httptest.NewRecorder()
		handleSelectsZip(rr, r)
		if rr.Code != want || (fetched > 0) != (want == 200) {
			t.Errorf("Sec-Fetch-Site %q: want %d, got %d with %d downloads", site, want, rr.Code, fetched)
		}
	}
}

func TestDocumentedOptionsMatch(t *testing.T) {
	b, err := os.ReadFile("docs/web-configs.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(b), "\n## Options\n")
	list, _, _ := strings.Cut(rest, "\n## ")
	documented := map[string]bool{}
	for _, m := range regexp.MustCompile("`([a-z0-9-]+)`").FindAllStringSubmatch(list, -1) {
		documented[m[1]] = true
	}
	for name := range allowedOptions {
		if !documented[name] {
			t.Errorf("%s is allowed but not in docs/web-configs.md", name)
		}
	}
	for name := range documented {
		// Values and section names the text mentions.
		if _, ok := allowedOptions[name]; !ok && !slices.Contains([]string{"true", "false"}, name) {
			t.Errorf("%s is in docs/web-configs.md but not allowed", name)
		}
	}
}

// galleryDL is what scripts/gallery-dl-names.py found in gallery-dl's source.
func galleryDL(t *testing.T) (names struct {
	Options map[string][]string
	Sites   []string
},
) {
	t.Helper()
	b, err := os.ReadFile("testdata/gallery-dl-options.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &names); err != nil {
		t.Fatal(err)
	}
	if len(names.Options) < 300 || len(names.Sites) < 300 {
		t.Fatalf("too few names: %d options, %d sites", len(names.Options), len(names.Sites))
	}
	return names
}

func TestEveryOtherOptionRefused(t *testing.T) {
	values := []string{`{}`, `{"limit":1}`, `{"username":{"limit":1}}`, `[]`, `["x"]`, `true`, `false`, `1`, `0`, `"x"`, `""`, `null`}
	places := []string{`{%q:%s}`, `{"extractor":{%q:%s}}`, `{"extractor":{"twitter":{%q:%s}}}`, `{"extractor":{"moebooru":{"konachan":{%q:%s}}}}`}
	refused := 0
	for name := range galleryDL(t).Options {
		_, allowed := allowedOptions[name]
		for i, place := range places {
			if allowed && (i == 1 || i == 2) {
				continue
			}
			for _, v := range values {
				if body := fmt.Sprintf(place, name, v); validateConfigJSON(body) == "" {
					t.Errorf("accepted: %s", body)
				}
			}
		}
		if !allowed {
			refused++
		}
	}
	if refused < 150 {
		t.Errorf("only %d refused options tried", refused)
	}
}

func TestObjectsOnlyForSites(t *testing.T) {
	names := galleryDL(t)
	if !slices.Equal(names.Sites, siteNames) {
		t.Error("gdlsites.go and testdata/gallery-dl-options.json differ: run make gallery-dl-names")
	}
	for _, site := range siteNames {
		if _, ok := names.Options[site]; ok {
			t.Errorf("the site %s has the name of an option", site)
		}
		if msg := validateConfigJSON(`{"extractor":{"` + site + `":{"username":"u"}}}`); msg != "" {
			t.Errorf("site %s: %s", site, msg)
		}
	}
	for name := range allowedOptions {
		if _, ok := names.Options[name]; !ok {
			t.Errorf("%s is allowed, but not an option of gallery-dl", name)
		}
		// cookies and headers take an object, but not a nested one.
		for _, place := range []string{`{"extractor":{%q:{"a":{"limit":1}}}}`, `{"extractor":{"twitter":{%q:{"a":{}}}}}`} {
			if body := fmt.Sprintf(place, name); validateConfigJSON(body) == "" {
				t.Errorf("accepted: %s", body)
			}
		}
	}
}

func TestErrorsCarryNoSecrets(t *testing.T) {
	const secret = "SECRET"
	for in, want := range map[string]string{
		"HttpError: '401 Unauthorized' for 'https://x.example/index.php?tags=a&api_key=SECRET'":       "HttpError: '401 Unauthorized' for 'https://x.example/index.php?…'",
		"HttpError: '404 Not Found' for 'https://x.example/p?tags=a'b)&api_key=SECRET&user_id=1'":     "HttpError: '404 Not Found' for 'https://x.example/p?…'",
		"HTTPSConnectionPool(host='x', port=443): Max retries exceeded with url: /p?key=SECRET (Cau)": "HTTPSConnectionPool(host='x', port=443): Max retries exceeded with url: /p?… (Cau)",
		"Invalid URL 'https://x.example/p?tags=a b&api_key=SECRET'":                                   "Invalid URL 'https://x.example/p?… b&…'",
		"cannot reach http://user:SECRET@proxy.example:3128/":                                         "cannot reach http://proxy.example:3128/",
		"cannot reach http://user:SEC/SECRET@proxy.example:3128":                                      "cannot reach http://proxy.example:3128",
		"for 'https://x.example/cb#access_token=SECRET'":                                              "for 'https://x.example/cb#…'",
		"for 'https://x.example/p?a;key=SECRET\u00a0SECRET'":                                          "for 'https://x.example/p?…'",
		"shared config not found (was it deleted?)":                                                   "shared config not found (was it deleted?)",
		"login failed: {'api_key': 'SECRET', 'user_id': '1', \"password\": \"SE SECRET\"}":            "login failed: {'api_key': …, 'user_id': '1', \"password\": …}",
		"token=SECRET refused, secret%3DSECRET%26a too, 'password': 'a?b SECRET'":                     "token=… refused, secret%3D… too, 'password': …",
		"Unexpected token: x":                        "Unexpected token: x",
		"for 'https://x.example/@user/media/12'":     "for 'https://x.example/@user/media/12'",
		"NotFoundError: post #12 could not be found": "NotFoundError: post #12 could not be found",
	} {
		got := withoutSecrets(in)
		if got != want || strings.Contains(got, secret) {
			t.Errorf("%q\n got %q\nwant %q", in, got, want)
		}
		if again := withoutSecrets(got); again != got {
			t.Errorf("not stable: %q, then %q", got, again)
		}
	}
	// Cut to length first, the end of a login would be missing and stay.
	long := "[error] " + strings.Repeat("x", 170) + " http://user:" + secret + strings.Repeat("y", 40) + "@h/"
	if got := lastLine(long); strings.Contains(got, secret) {
		t.Errorf("login in a long message: %q", got)
	}
}

func TestPollErrorStoredAndShownWithoutSecrets(t *testing.T) {
	fake := filepath.Join(t.TempDir(), "gdl")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho \"[x][error] '401' for 'https://x.example/p?api_key=SECRET'\" >&2\nexit 4\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	old := cfg.GDL
	cfg.GDL = fake
	defer func() { cfg.GDL = old }()
	for what, poll := range map[string]func(){
		"poll": func() { pollSourceSnapshot("A", "http://a/", "Alpha", "", "", "") },
		"scan": func() { pollSourceFull("A", "http://a/", "Alpha", "", "", "") },
		// Stored by a version that did not cut the message.
		"older version": func() {
			if err := store.SetSourceError(bg, "A", "'401' for 'https://x.example/p?api_key=SECRET'", now()); err != nil {
				t.Fatal(err)
			}
		},
	} {
		newStore()
		addSource("A", "Alpha", "http://a/")
		poll()
		if stored := getSource("A").LastError; what != "older version" && (stored == "" || strings.Contains(stored, "SECRET")) {
			t.Errorf("%s: stored %q", what, stored)
		}
		rr := httptest.NewRecorder()
		handleSources(rr, httptest.NewRequestWithContext(t.Context(), "GET", "/api/sources", nil))
		if body := rr.Body.String(); strings.Contains(body, "SECRET") || !strings.Contains(body, "401") {
			t.Errorf("%s: shown %s", what, body)
		}
	}
}
