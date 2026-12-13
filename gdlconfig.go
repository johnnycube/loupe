package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

/*
What a gallery-dl config entered through the web may contain.

gallery-dl's configuration is as powerful as a shell: some options evaluate
Python, start programs, load modules, or read and write files. Loupe has no
login, so a config that arrives over HTTP is limited to the options listed here;
everything else is refused. The list is about gallery-dl's own code, not its
documentation: each option was followed to where its value is used, in the version
the Dockerfile pins. docs/web-configs.md is the same list for readers (a test
keeps the two equal), and it says how to check an option before adding it.

The server's own config can hold logins, and a visitor chooses the address of a
source. So an option is only allowed if it cannot send those logins to another
host, or back to the visitor, whatever the address is.

Config files on the server are the operator's and are not checked.
*/

// optionCheck reports whether a JSON value is acceptable for an option.
type optionCheck func(v any) bool

// plainWords are values no site module could mistake for anything but a choice, a
// number or a date: no slash, quote, brace or control character.
var plainWords = regexp.MustCompile(`^[A-Za-z0-9 _,.:+=-]*$`)

func isFlag(v any) bool {
	_, ok := v.(bool)
	return ok
}

func isNumber(v any) bool {
	n, ok := v.(json.Number)
	if !ok {
		return false
	}
	f, err := n.Float64()
	return err == nil && !math.IsInf(f, 0)
}

// isText accepts any string without control characters. gallery-dl treats a
// string that starts with a form feed as a program in several places.
func isText(v any) bool {
	s, ok := v.(string)
	return ok && !strings.ContainsFunc(s, unicode.IsControl)
}

func isWord(v any) bool {
	s, ok := v.(string)
	return ok && plainWords.MatchString(s)
}

func isListOf(check optionCheck) optionCheck {
	return func(v any) bool {
		l, ok := v.([]any)
		return ok && !slices.ContainsFunc(l, func(e any) bool { return !check(e) })
	}
}

func isEither(checks ...optionCheck) optionCheck {
	return func(v any) bool {
		return slices.ContainsFunc(checks, func(c optionCheck) bool { return c(v) })
	}
}

// isTextMap accepts an object whose names and values are plain strings.
func isTextMap(v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	for k, e := range m {
		if !isText(k) || !isText(e) {
			return false
		}
	}
	return true
}

// isUserAgent refuses the two forms that make gallery-dl start a program to ask
// it for its user agent: "browser" and "@<program>".
func isUserAgent(v any) bool {
	s, ok := v.(string)
	return ok && isText(s) && s != "browser" && !strings.HasPrefix(s, "@")
}

// plainHeaders are the request headers that only describe the browser. All others
// are refused: Host decides which cookies are sent, Cookie and Authorization go
// to every host a module talks to, and the rest (Proxy-*, X-Forwarded-*, length
// and connection headers, tokens under any name) can change where, how or as whom
// a request arrives.
var plainHeaders = regexp.MustCompile(`(?i)^(accept|accept-language|cache-control|dnt|origin|pragma|referer|` +
	`sec-ch-ua(-[a-z-]+)?|sec-fetch-(dest|mode|site|user)|sec-gpc|upgrade-insecure-requests|user-agent|x-requested-with)$`)

func isPlainHeaders(v any) bool {
	m, ok := v.(map[string]any)
	if !ok || !isTextMap(v) {
		return false
	}
	for name := range m {
		if !plainHeaders.MatchString(name) {
			return false
		}
	}
	return true
}

var isChoice = isEither(isFlag, isNumber, isWord, isListOf(isEither(isNumber, isWord)))

// optionGroup is a set of options that take the same kind of value.
type optionGroup struct {
	check   optionCheck
	accepts string // what the message and the documentation call the value
	names   string // space-separated
}

var optionGroups = []optionGroup{
	{isEither(isText, isNumber, isFlag), "text", `
		username password api-key api-secret api-token access-token
		access-token-secret refresh-token client-id client-secret user-id token
		csrf crt fb-dtsg lsd passwords referer`},
	{isTextMap, "an object of names and text values", "cookies"},
	{isEither(isPlainHeaders, isWord), "headers that describe the browser, such as Accept-Language", "headers"},
	{isUserAgent, `text, but neither "browser" nor a program`, "user-agent"},
	{isListOf(isText), "a list of text", "whitelist-tags blacklist-tags"},
	// Connection and pace.
	{isChoice, "a choice, a number, or a list of them", `
		browser timeout retries retries-api retry-codes request-interval
		sleep sleep-request sleep-retries sleep-429 sleep-extractor`},
	// Which files of a gallery are listed.
	{isChoice, "a choice, a number, or a list of them", `
		file-range image-range post-range child-range chapter-range
		file-unique image-unique post-unique child-unique chapter-unique
		date-after date-before date-min date-max page-reverse chapter-reverse`},
	// Options of single sites.
	{isChoice, "a choice, a number, or a list of them", `
		ads allowed animated announcements api archives article articles
		attachments audio author-followups avatar banners bgm bought captions cards
		cards-blacklist comments comments-avatars contexts conversations covers
		data-saver depth descriptions dms embeds emoticons epilepsy exif expand
		extensions external extra favorites files filter flash flat folders format
		formats full-series fullsize gif gifs group humor image-revisions include
		info inline intermediary journals lang layout likes limit livephoto mature
		max-posts max-rating metadata metadata-bookmark morecomments movies mp4
		mviews notes nsfw offset only order order-files order-posts order-revisions
		orderby original pagination period photos pinned posts previews pro-first
		profile public quality quality-videos quoted quoted-expand ratings reblogs
		recursion recursive related renotes replies replurk reposts retweets
		revisions sanity search-limit search-pagination search-results search-stop
		search-threshold sections selftext sent-requests showmore showreplies size
		size-max sort source split static static-videos stories strategy subalbums
		subcategories subfolders subtitles svg tags text text-posts text-tweets
		threads threshold thumbnails tiktok-range tweet-endpoint twitpic ugoira
		unavailable unique untagged videos width zip`},
}

// allowedOptions maps an option to its group.
var allowedOptions = func() map[string]optionGroup {
	m := map[string]optionGroup{}
	for _, g := range optionGroups {
		for _, n := range strings.Fields(g.names) {
			m[n] = g
		}
	}
	return m
}()

// allowCommandsFromWeb switches the check off, for an operator whose own login
// stands in front of Loupe and who trusts everyone behind it with a shell.
// A value that is neither yes nor no leaves the check on.
func allowCommandsFromWeb() bool {
	on, err := strconv.ParseBool(env("LOUPE_ALLOW_COMMANDS_FROM_WEB", "false"))
	return err == nil && on
}

// allowCommandsNotice is what to print about that switch at start, "" if nothing.
func allowCommandsNotice() string {
	v := env("LOUPE_ALLOW_COMMANDS_FROM_WEB", "")
	if allowCommandsFromWeb() {
		return "WARNING: LOUPE_ALLOW_COMMANDS_FROM_WEB is on - whoever can open Loupe can run commands as its user"
	}
	if _, err := strconv.ParseBool(v); v != "" && err != nil {
		return fmt.Sprintf("WARNING: LOUPE_ALLOW_COMMANDS_FROM_WEB=%q is neither true nor false - configs from the web stay limited", v)
	}
	return ""
}

func refusedOption(path []string, accepts string) error {
	name := trunc(strings.Join(path, "."), 120)
	if accepts != "" {
		return fmt.Errorf("gallery-dl option %q only accepts %s here; anything else belongs in a config file on the server", name, accepts)
	}
	return fmt.Errorf("gallery-dl option %q is not allowed here; it belongs in a config file on the server", name)
}

// checkExtractor checks the extractor object: options for all sites, and objects
// with the options of one site. Only the sites in siteNames may hold an object.
// Anywhere else gallery-dl would take the object as the value of an option of that
// name, where {} means false and {"x": 1} true.
func checkExtractor(extractor map[string]any) error {
	dropComments(extractor)
	for _, name := range slices.Sorted(maps.Keys(extractor)) {
		site, isObject := extractor[name].(map[string]any)
		if !isObject || !slices.Contains(siteNames, name) {
			if err := checkOption([]string{"extractor", name}, extractor[name]); err != nil {
				return err
			}
			continue
		}
		dropComments(site)
		for _, option := range slices.Sorted(maps.Keys(site)) {
			if err := checkOption([]string{"extractor", name, option}, site[option]); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkOption checks one option, named by its full path.
func checkOption(path []string, v any) error {
	opt, ok := allowedOptions[path[len(path)-1]]
	if _, isObject := v.(map[string]any); !ok && isObject && len(path) == 2 {
		return fmt.Errorf("%q is neither an option allowed here nor a site gallery-dl knows; it belongs in a config file on the server",
			trunc(strings.Join(path, "."), 120))
	}
	if !ok {
		return refusedOption(path, "")
	}
	if v != nil && !opt.check(v) {
		return refusedOption(path, opt.accepts)
	}
	return nil
}

// dropComments removes the "//" and "#" members people use as comments.
func dropComments(m map[string]any) {
	for _, k := range []string{"//", "#"} {
		if _, ok := m[k].(string); ok {
			delete(m, k)
		}
	}
}

// webConfig checks a config that came through the web and returns what gallery-dl
// may be given: the checked value encoded anew, never the original text, which
// another JSON parser could read differently (a repeated key, for one).
func webConfig(body string) ([]byte, error) {
	if !json.Valid([]byte(body)) {
		return nil, fmt.Errorf("config is not valid JSON")
	}
	if allowCommandsFromWeb() {
		return []byte(body), nil
	}
	var v any
	dec := json.NewDecoder(bytes.NewReader([]byte(body)))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("config is not valid JSON")
	}
	root, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("config must be a JSON object")
	}
	dropComments(root)
	// gallery-dl lets an option at the root override every other level, so only
	// the extractor tree is accepted there.
	for _, name := range slices.Sorted(maps.Keys(root)) {
		extractor, ok := root[name].(map[string]any)
		if name != "extractor" || !ok {
			return nil, refusedOption([]string{name}, "")
		}
		if err := checkExtractor(extractor); err != nil {
			return nil, err
		}
	}
	return json.Marshal(root)
}

// validateConfigJSON returns "" if s is empty or a config that may be saved;
// otherwise a user-facing error message.
func validateConfigJSON(s string) string {
	if s == "" {
		return ""
	}
	if len(s) > 100000 {
		return "config JSON is too large"
	}
	if _, err := webConfig(s); err != nil {
		return err.Error()
	}
	return ""
}

/* ------------------------------------------------------------ config files */

// configFileError is the one answer for a config file that cannot be used,
// whether it is missing, not a file, or outside the folder: whoever asks must not
// learn from it which files the server has.
const configFileError = "config file not found: it must be a file in the server's gallery-dl config folder (LOUPE_CONFIG_DIR)"

// expandPath resolves a leading ~/ to the user's home dir so source config
// paths can be entered the natural way (e.g. ~/.config/gallery-dl/booru.conf).
func expandPath(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

// gdlConfigDir is the folder whose config files a source may name. It is the
// operator's: Loupe never writes there. Default is gallery-dl's own folder.
func gdlConfigDir() string {
	if dir := env("LOUPE_CONFIG_DIR", ""); dir != "" {
		return expandPath(dir)
	}
	if xdg := env("XDG_CONFIG_HOME", ""); xdg != "" {
		return filepath.Join(xdg, "gallery-dl")
	}
	return expandPath("~/.config/gallery-dl")
}

// configFilePath resolves the config file of a source, "" if it may not be used.
// The comparison is on the cleaned path: a link inside the folder was put there
// by the operator, and a path with ".." no longer contains any. A "$" is refused
// because gallery-dl replaces variables in the path after this check.
func configFilePath(name string) string {
	dir, err := filepath.Abs(gdlConfigDir())
	if err != nil {
		return ""
	}
	path := expandPath(name)
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	rel, err := filepath.Rel(dir, path)
	if err != nil || !filepath.IsLocal(rel) {
		return ""
	}
	path = filepath.Join(dir, rel)
	if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() || strings.Contains(path, "$") {
		return ""
	}
	return path
}

/* --------------------------------------------------------------- arguments */

// siteHosts are the sites whose module in gallery-dl takes the host from the
// address and accepts more names than the site has, so that anybody could register
// one and receive the cookies and logins meant for the site. A host that looks like
// the site has to be one of the names, or below one. Where the pattern combines
// parts of names, only combinations known to be the site's are here.
// scripts/gallery-dl-names.py reports new patterns of that kind.
var siteHosts = []struct {
	looksLike *regexp.Regexp
	names     string // the first one is suggested in the message
}{
	{regexp.MustCompile(`(^|\.)pinterest\.`), `pinterest.com pinterest.at pinterest.ca pinterest.ch pinterest.cl
		pinterest.co.kr pinterest.co.uk pinterest.com.au pinterest.com.mx pinterest.de pinterest.dk pinterest.es
		pinterest.fr pinterest.ie pinterest.it pinterest.jp pinterest.nz pinterest.ph pinterest.pt pinterest.se`},
	{regexp.MustCompile(`(^|\.)bunkr+\.`), `bunkr.cr bunkr.ac bunkr.ax bunkr.black bunkr.by bunkr.cat bunkr.ci bunkr.cx
		bunkr.fi bunkr.is bunkr.la bunkr.lv bunkr.media bunkr.ph bunkr.pk bunkr.ps bunkr.red bunkr.ru bunkr.si
		bunkr.site bunkr.sk bunkr.su bunkr.sx bunkr.to bunkr.ws bunkrr.ru bunkrr.su`},
	{regexp.MustCompile(`(^|\.)xhamster\d?\.`), `xhamster.com xhamster.desi xhamster.one xhamster.porncache.net`},
	{regexp.MustCompile(`(^|\.)(1st)?hiper(dex|toon)\d?\.`), `hiperdex.com`},
	{regexp.MustCompile(`(^|\.)((manga|comic|read)park|parkmanga|mpark)\.`), `mangapark.net mangapark.com mangapark.io
		mangapark.me mangapark.org mangapark.to mpark.to parkmanga.com parkmanga.net parkmanga.org`},
	{regexp.MustCompile(`(^|\.)fapreactor`), `fapreactor.com`},
	{regexp.MustCompile(`(^|\.)img(drive|taxi|wallet)\.`), `imgdrive.net imgtaxi.com imgwallet.com`},
}

// sourceURL matches an address every program reads the same way: no login, no
// backslash, a host of plain names, and a "/" before anything else. gallery-dl
// recognises a site by the text, but the library that opens the address would end
// the host at a "#" or "?", and turns letters outside ASCII into others.
var sourceURL = regexp.MustCompile(`^([Hh][Tt][Tt][Pp][Ss]?://)((?:[A-Za-z0-9_-]+\.)*[A-Za-z0-9_-]+)(:[0-9]{1,5})?(/[^\\\x00-\x1f\x7f]*)?$`)

const sourceURLHelp = "need an http(s) gallery URL, such as https://site.example/gallery: no login in it, a / behind the host name, " +
	`no \ anywhere, and a host name of a-z, 0-9, "-", "_" and "." (xn--... for others)`

// checkedSourceURL returns the address of a source as gallery-dl gets it, put
// together from the checked parts, or a user-facing error message.
func checkedSourceURL(s string) (checked, errMsg string) {
	m := sourceURL.FindStringSubmatch(s)
	if m == nil {
		return "", sourceURLHelp
	}
	host := strings.ToLower(m[2])
	for _, site := range siteHosts {
		names := strings.Fields(site.names)
		if site.looksLike.MatchString(host) && !slices.ContainsFunc(names, func(name string) bool {
			return host == name || strings.HasSuffix(host, "."+name)
		}) {
			return "", fmt.Sprintf("%s is not a known name of this site - use the same address on %s", trunc(host, 80), names[0])
		}
	}
	var rest strings.Builder
	for _, c := range []byte(m[4]) {
		if c <= ' ' || c >= 0x7f || strings.IndexByte("\"<>`", c) >= 0 {
			fmt.Fprintf(&rest, "%%%02X", c)
		} else {
			rest.WriteByte(c)
		}
	}
	return strings.ToLower(m[1]) + host + m[3] + rest.String(), ""
}

// fixedOptions are set on every run, over all config files. Likes on Bluesky are read
// from the server that hosts the account in the address, and gallery-dl sends that
// server the session of the login. With getActorLikes it asks Bluesky itself, which
// shows the likes of the account that is logged in. The module needs no cookies,
// but would send them to such servers as well.
var fixedOptions = []string{
	"-o", "extractor.bluesky.likes.endpoint=getActorLikes",
	"-o", "extractor.bluesky.cookies=null",
}

// pollArgs assembles the gallery-dl arguments in front of --range for one source,
// and the address to put behind it. The address is checked here again: one in the
// database may be older than the check on saving, or come from an import.
func pollArgs(url, cfgFile, cfgJSON, cfgID string) (pre []string, checkedURL string, cleanup func(), errMsg string) {
	checkedURL, errMsg = checkedSourceURL(url)
	if errMsg != "" {
		return nil, "", func() {}, errMsg
	}
	pre, cleanup, errMsg = buildConfigArgs(cfgFile, cfgJSON, cfgID)
	return append(slices.Clone(fixedOptions), pre...), checkedURL, cleanup, errMsg
}

// buildConfigArgs assembles gallery-dl -c flags for a source's shared config
// (by id), config file, and inline JSON (the JSON bodies staged to temp files).
// Per-source config *adds* to gallery-dl's default config files; they apply in
// order (later overrides earlier), so we layer: defaults -> shared config ->
// file -> inline JSON (most specific wins). The shared config is resolved from
// the store on every poll, so editing it propagates to every referencing source.
// The returned cleanup must always be called; errMsg is non-empty if unusable.
func buildConfigArgs(cfgFile, cfgJSON, cfgID string) (pre []string, cleanup func(), errMsg string) {
	var s stagedConfigs
	// Shared config first: it is the common base that the source's own file and
	// inline JSON then refine.
	err := s.addShared(cfgID)
	if err == nil && cfgFile != "" {
		err = s.addFile(cfgFile)
	}
	if err == nil {
		err = s.add("inline config", cfgJSON)
	}
	if err != nil {
		return nil, s.cleanup, err.Error()
	}
	return s.args, s.cleanup, ""
}

// stagedConfigs collects -c arguments and the temp files behind them.
type stagedConfigs struct{ args, tmps []string }

func (s *stagedConfigs) cleanup() {
	for _, n := range s.tmps {
		_ = os.Remove(n)
	}
}

// add checks a stored JSON body and writes it to a temp file. Every config from
// the database passes here on every run, whenever and however it got stored.
func (s *stagedConfigs) add(what, body string) error {
	if strings.TrimSpace(body) == "" {
		return nil
	}
	checked, err := webConfig(body)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	tmp, err := os.CreateTemp("", "loupe-cfg-*.json")
	if err != nil {
		return fmt.Errorf("could not stage %s: %w", what, err)
	}
	s.tmps = append(s.tmps, tmp.Name())
	_, err = tmp.Write(checked)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("could not stage %s: %w", what, err)
	}
	s.args = append(s.args, "-c", tmp.Name())
	return nil
}

func (s *stagedConfigs) addShared(id string) error {
	if id == "" {
		return nil
	}
	c, ok, err := store.GetConfig(context.Background(), id)
	if err != nil {
		return fmt.Errorf("could not load shared config: %w", err)
	}
	if !ok {
		return fmt.Errorf("shared config not found (was it deleted?)")
	}
	return s.add("shared config", c.ConfigJSON)
}

func (s *stagedConfigs) addFile(name string) error {
	path := configFilePath(name)
	if path == "" {
		return fmt.Errorf("%s", configFileError)
	}
	s.args = append(s.args, "-c", path)
	return nil
}

/* ---------------------------------------------------------------- messages */

var (
	word     = regexp.MustCompile(`\S+`)
	urlLogin = regexp.MustCompile(`//([^/\s]*|[^/\s:]+:\S*)@`)
	keyValue = regexp.MustCompile(`(?i)((?:api[-_]?key|token|password|secret)(?:=|%3D|['"]: ?))(?:'[^']*'|"[^"]*"|[^\s…]\S*)`)
	wordEnd  = regexp.MustCompile(`['")\]}>.,:]*$`)
)

// withoutSecrets cuts login and query from the addresses in a message. gallery-dl
// prints the full address of a failed request, API keys from the server's config
// included, and everybody who can open Loupe reads the message. Everything up to
// the next space goes: an address may contain quotes and brackets, and a visitor
// could put one in front of the key. Outside addresses, the value behind a name
// like api_key goes.
func withoutSecrets(msg string) string {
	msg = word.ReplaceAllStringFunc(msg, func(w string) string {
		w = urlLogin.ReplaceAllString(w, "//")
		marks := "?&;"
		if strings.Contains(w, "/") {
			marks += "#"
		}
		start, end := strings.IndexAny(w, marks), wordEnd.FindString(w)
		if start < 0 || start+1+len(end) >= len(w) {
			return w // no query, or a question mark at the end of a sentence
		}
		return w[:start+1] + "…" + end
	})
	return keyValue.ReplaceAllString(msg, "${1}…")
}
