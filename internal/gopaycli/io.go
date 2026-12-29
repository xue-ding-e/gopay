package gopaycli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/internal/paywire"
)

const (
	requestLimit = 4 << 20
	keyLimit     = 64 << 10
	keyFlags     = " merchant-private-key-file platform-public-key-file"
)

var (
	idPattern     = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)
	orderPattern  = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)
	amountPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,13})\.[0-9]{2}$`)
	fenPattern    = regexp.MustCompile(`^[1-9][0-9]{0,17}$`)
)

func validID(value string, limit int) bool {
	return len(value) <= limit && idPattern.MatchString(value)
}
func validOrder(value string, limit int) bool {
	return len(value) <= limit && orderPattern.MatchString(value)
}
func validYuan(value string) bool { return amountPattern.MatchString(value) && value != "0.00" }
func sameYuan(got, want string) bool {
	if !validYuan(want) {
		return false
	}
	whole, fraction, _ := strings.Cut(got, ".")
	if len(fraction) > 2 || whole == "" || strings.HasSuffix(got, ".") {
		return false
	}
	return whole+"."+(fraction + "00")[:2] == want
}

func validEvidence(v evidence) bool {
	return (v.Status == "" || validID(v.Status, 32)) && (v.ReturnCode == "" || validID(v.ReturnCode, 32)) && (v.Transaction == "" || validID(v.Transaction, 128))
}

func (r runner) read(path string, limit int) ([]byte, error) {
	in := r.in
	if path != "-" {
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > int64(limit) {
			return nil, invalid("invalid input file")
		}
		f, err := os.Open(path)
		if err != nil {
			return nil, invalid("unreadable input file")
		}
		defer f.Close()
		actual, err := f.Stat()
		if err != nil || !os.SameFile(info, actual) {
			return nil, invalid("input file changed")
		}
		in = f
	}
	if in == nil {
		return nil, invalid("missing input")
	}
	b, err := io.ReadAll(io.LimitReader(in, int64(limit)+1))
	if err != nil || len(b) == 0 || len(b) > limit {
		return nil, invalid("invalid input size")
	}
	return b, nil
}

func readKey(file, env string) (string, error) {
	var data []byte
	if file != "" {
		b, err := (runner{}).read(file, keyLimit)
		if err != nil {
			return "", err
		}
		data = b
	} else {
		data = []byte(os.Getenv(env))
	}
	if len(data) == 0 || len(data) > keyLimit {
		return "", invalid("key material is missing or too large")
	}
	if utf8.Valid(data) && !bytes.ContainsRune(data, 0) {
		data = bytes.TrimSpace(data)
	}
	if len(data) == 0 {
		return "", invalid("key material is empty")
	}
	return string(data), nil
}

func (c *call) keys(prefix string) (string, string, error) {
	priv, err := readKey(c.args["merchant-private-key-file"], "GOPAY_"+prefix+"_MERCHANT_PRIVATE_KEY")
	if err != nil {
		return "", "", err
	}
	pub, err := readKey(c.args["platform-public-key-file"], "GOPAY_"+prefix+"_PLATFORM_PUBLIC_KEY")
	if err != nil {
		return "", "", err
	}
	return priv, pub, nil
}

// textFields 限定允许的字段、大小写和字符串类型。不会把任意 JSON 透传给网关。
func (c *call) textFields(allowed string) (map[string]string, error) {
	var data map[string]json.RawMessage
	if paywire.DecodeObject(c.body, paywire.Limit, &data) != nil || len(data) == 0 {
		return nil, invalid("expected one JSON object")
	}
	out := make(map[string]string, len(data))
	for k, raw := range data {
		var value string
		if k == "" || strings.ContainsAny(k, " \r\t\n") || !strings.Contains(" "+allowed+" ", " "+k+" ") || json.Unmarshal(raw, &value) != nil || value == "" ||
			strings.TrimSpace(value) != value || strings.ContainsAny(value, "\r\n\x00") {
			return nil, invalid("unexpected, empty or invalid request field")
		}
		out[k] = value
	}
	return out, nil
}

func matches(want, got string) bool { return want == "" || want == got }

func safeLaunchPath(name string) bool {
	if name == "-" {
		return false
	}
	dir, err := os.Stat(filepath.Dir(name))
	if err != nil || !dir.IsDir() {
		return false
	}
	_, err = os.Lstat(name)
	return errors.Is(err, os.ErrNotExist)
}

func httpsURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(s, "#\\ \t")
}
func date(s string) bool {
	d, err := time.Parse("20060102", s)
	return err == nil && d.Format("20060102") == s
}

// digest 绑定本次请求的完整参数、文件内容、环境与 SDK 版本。不读取密钥。
// 它用于确认参数一致性，不替代商户授权。
func (c *call) digest() string {
	fields := make(map[string]string, len(c.args))
	for k, v := range c.args {
		switch k {
		case "live", "confirm", "dry-run", "request-file", "timeout":
			continue
		default:
			fields[k] = v
		}
	}
	input, _ := json.Marshal(struct {
		Version string
		Host    string
		Plan    plan
		Fields  map[string]string
		Body    [32]byte
	}{gopay.Version, c.host, c.plan, fields, sha256.Sum256(c.body)})
	return hash(input)
}

func hash(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// 对相同环境、渠道、商户、业务类型及请求号，只允许首次发出。
// 请求摘要包含金额和收款资料，去重标识则刻意排除这些可变字段。
func (c *call) reservationName() string {
	return hash([]byte(strings.Join([]string{c.Environment, c.Provider, c.merchant, c.scope, c.Reference}, "\x00"))) + ".intent"
}

func reserve(dir string, c *call) error {
	if dir == "" {
		dir = os.Getenv("GOPAY_STATE_DIR")
	}
	if dir == "" {
		path, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(path, "gopay", "operations")
	}
	if !filepath.IsAbs(dir) {
		return errors.New("absolute state directory required")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		return errors.New("private state directory required")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	f, err := root.OpenFile(c.reservationName(), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	// 即使中途退出也保留占位。结果不明确时只查询，不自动清除记录。
	_, writeErr := io.WriteString(f, c.digest()+"\n")
	syncErr := f.Sync()
	closeErr := f.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		d, err := root.Open(".")
		if err != nil {
			return err
		}
		defer d.Close()
		return d.Sync()
	}
	return nil
}

// 限制一次命令最多进入一次 RoundTrip，不把敏感信息交给其他地址。
type transport struct {
	base    http.RoundTripper
	dir     string
	call    *call
	blocked string
	sent    bool
}

func newTransport(r runner, c *call) *transport {
	base := r.transport
	if base == nil {
		base = http.DefaultTransport
	}
	return &transport{base: base, dir: r.stateDir, call: c}
}

func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	c := t.call
	if t.sent || t.blocked != "" || c.kind != query && c.kind != submit || c.args["live"] == "" || req.URL.Scheme != "https" || req.URL.Host != c.host || req.URL.User != nil || req.Context().Err() != nil {
		if req.Body != nil {
			_ = req.Body.Close()
		}
		return nil, paywire.ErrEndpoint
	}
	if c.kind == submit {
		if err := reserve(t.dir, c); err != nil {
			t.blocked = "cannot reserve submission, check private state directory"
			if errors.Is(err, os.ErrExist) {
				t.blocked = "request already reserved, query the original reference"
			}
			if req.Body != nil {
				_ = req.Body.Close()
			}
			return nil, paywire.ErrTransport
		}
	}
	t.sent = true
	return t.base.RoundTrip(req)
}

func saveLaunch(path string, values map[string]string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	writeErr := json.NewEncoder(f).Encode(values)
	return errors.Join(writeErr, f.Sync(), f.Close())
}
