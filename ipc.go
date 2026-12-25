//go:build !js

package mygo

import (
	"context"
	"errors"
	"fmt"
	"log"
	"reflect"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"github.com/egoist/mygo/internal/jsonlite"
	"github.com/egoist/mygo/internal/tsgen"
)

type service struct {
	name     string
	typ      reflect.Type
	methods  []*method
	internal bool
}

type method struct {
	service string
	name    string
	fn      reflect.Value
	// recv, if valid, is the value the service was bound as, and the first
	// argument of fn: a method expression from the table of mygo build
	// (BindMethods) takes its receiver as an argument.
	recv     reflect.Value
	ctx      bool
	params   []reflect.Type
	variadic bool
	// chans marks the parameters that are channels (*Channel[T]), if any
	// is (streams).
	chans   []bool
	streams bool
	// sources marks the parameters that are sources (*Source[T]), which
	// the page fills, and hasSources tells that any is.
	sources    []bool
	hasSources bool
	result     reflect.Type
	hasErr     bool
	pc         uintptr
	// direct, if set, is the whole method: a window's own, which needs no
	// reflection and no codec (windowMethods).
	direct func(ctx context.Context, args []rawValue) (any, error)
}

type eventInfo struct {
	name string
	typ  reflect.Type
	pc   uintptr
	file string
	line int
}

var ipc struct {
	sync.RWMutex
	services []*service
	methods  map[string]*method
	events   []*eventInfo
	// writeClient is WriteTypeScript once the app bound a service or
	// declared an event, which App.Run calls under MYGO_GENERATE: an app
	// that binds nothing writes no client, and links no generator.
	writeClient func(path string) error
}

var (
	contextType = reflect.TypeFor[context.Context]()
	errorType   = reflect.TypeFor[error]()
)

// Bind exposes the exported methods of each service to the frontend. The
// generated TypeScript client (see `mygo generate`) turns
//
//	type Greeter struct{}
//
//	// Greet returns a greeting.
//	func (Greeter) Greet(name string) (string, error)
//
// into a typed `Greeter.greet(name: string): Promise<string>` function.
//
// Arguments and results are encoded as JSON. A method may take a
// context.Context as its first parameter: it is canceled when the calling
// page navigates away or its window closes, and CallerWindow returns the
// calling window from it. A method may return nothing, a value, an error, or
// a value and an error; a non-nil error rejects the promise on the
// JavaScript side. Calls run on their own goroutine.
//
// The service is named after its type; Bind panics if the name is taken or a
// method uses a type that cannot be encoded as JSON (channels, functions).
func Bind(services ...any) {
	linkClient()
	for _, s := range services {
		if err := bind("", s, false); err != nil {
			panic(err)
		}
	}
}

// BindAs is Bind with an explicit service name, for services whose type
// names collide.
func BindAs(name string, service any) {
	linkClient()
	if err := bind(name, service, false); err != nil {
		panic(err)
	}
}

func bind(name string, svc any, internal bool) error {
	v := reflect.ValueOf(svc)
	if !v.IsValid() {
		return errors.New("mygo: cannot bind nil")
	}
	t := v.Type()
	base := t
	if base.Kind() == reflect.Pointer {
		base = base.Elem()
	}
	if name == "" {
		name = base.Name()
	}
	if name == "" {
		return fmt.Errorf("mygo: cannot bind %s: type has no name, use BindAs", t)
	}
	if !internal && !tsgen.IsIdentifier(name) {
		return fmt.Errorf("mygo: service name %q is not a valid identifier", name)
	}
	s := &service{name: name, typ: t, internal: internal}
	ms, err := listMethods(t, v, name)
	// The table of mygo build is registered by an init function that runs after
	// the package-level variables of main and the init functions of its imports,
	// where this Bind may be. The service takes its place now, and its methods when
	// BindMethods or App.Run comes.
	if ok, err := pendBind(err, s, v); ok {
		return err
	}
	if err != nil {
		return err
	}
	s.methods = ms
	if len(s.methods) == 0 {
		return fmt.Errorf("mygo: %s has no exported methods to bind", t)
	}
	return register(s)
}

// register adds the bound service s.
func register(s *service) error {
	linkCodec() // the values of its methods are coded with it
	ipc.Lock()
	defer ipc.Unlock()
	if ipc.methods == nil {
		ipc.methods = map[string]*method{}
	}
	if x := serviceNamed(s.name); x == nil {
		ipc.services = append(ipc.services, s)
	} else if x.internal && s.internal {
		// MyGo's own services may be bound in parts, as mygo:window is.
		x.methods = append(x.methods, s.methods...)
	} else {
		return fmt.Errorf("mygo: a service named %s is already bound", s.name)
	}
	for _, m := range s.methods {
		ipc.methods[s.name+"."+m.name] = m
	}
	return nil
}

// serviceNamed returns the bound service of that name, or nil. ipc must be
// locked.
func serviceNamed(name string) *service {
	for _, x := range ipc.services {
		if x.name == name {
			return x
		}
	}
	return nil
}

// newMethod makes the method name of service, which calls fn, a func.
func newMethod(service, name string, fn reflect.Value) (*method, error) {
	return newMethodRecv(service, name, fn, reflect.Value{})
}

// newMethodRecv is newMethod for a fn that is a method expression: its first
// parameter is the receiver, which call passes as recv (it is invalid when fn
// is a method value, which has none).
func newMethodRecv(service, name string, fn, recv reflect.Value) (*method, error) {
	ft := fn.Type()
	mi := &method{service: service, name: name, fn: fn, recv: recv, variadic: ft.IsVariadic()}
	where := service + "." + name
	start := 0
	if recv.IsValid() {
		start = 1 // the receiver is not a parameter of the method
	}
	if ft.NumIn() > start && ft.In(start) == contextType {
		mi.ctx = true
		start++
	}
	for i := start; i < ft.NumIn(); i++ {
		p := ft.In(i)
		isChan := p.Implements(channelParamType)
		isSource := p.Implements(sourceParamType)
		t := p
		if isChan {
			t = reflect.Zero(p).Interface().(channelParam).valueType()
		}
		if isSource {
			t = reflect.Zero(p).Interface().(sourceParam).valueType()
		}
		if err := validateType(t); err != nil {
			return nil, fmt.Errorf("mygo: %s: parameter %d: %w", where, i-start+1, err)
		}
		mi.params = append(mi.params, p)
		mi.chans = append(mi.chans, isChan)
		mi.sources = append(mi.sources, isSource)
		mi.hasSources = mi.hasSources || isSource
		mi.streams = mi.streams || isChan
	}
	switch ft.NumOut() {
	case 0:
	case 1:
		if ft.Out(0) == errorType {
			mi.hasErr = true
		} else {
			mi.result = ft.Out(0)
		}
	case 2:
		if ft.Out(1) != errorType {
			return nil, fmt.Errorf("mygo: %s: the second result must be an error", where)
		}
		mi.result, mi.hasErr = ft.Out(0), true
	default:
		return nil, fmt.Errorf("mygo: %s: methods may return at most a value and an error", where)
	}
	if mi.result != nil {
		if err := validateType(mi.result); err != nil {
			return nil, fmt.Errorf("mygo: %s: result: %w", where, err)
		}
	}
	return mi, nil
}

// validateType reports an error if values of type t cannot cross the IPC
// boundary.
func validateType(t reflect.Type) error {
	if hasChannel(t, map[reflect.Type]bool{}) {
		return fmt.Errorf("type %s holds a Channel, which can only be a parameter", t)
	}
	if hasSource(t, map[reflect.Type]bool{}) {
		return fmt.Errorf("type %s holds a Source, which can only be a parameter", t)
	}
	return tsgen.Validate(t)
}

func lookupMethod(name string) *method {
	ipc.RLock()
	defer ipc.RUnlock()
	if m := ipc.methods[name]; m != nil {
		return m
	}
	return windowMethods[name]
}

// call calls the method for the page of w whose context is page and whose
// token is token. parent is the context for this call.
func (m *method) call(w *Window, page, parent context.Context, token string, args []rawValue) (result any, err error) {
	ctx, cancel := parent, context.CancelFunc(nil)
	var chans []*channel
	if m.streams {
		// The page closing a channel cancels the call. The channels close
		// when it returns, before its result is sent.
		ctx, cancel = context.WithCancel(parent)
		defer func() {
			for _, c := range chans {
				c.close(closedByGo)
			}
			cancel()
		}()
	}
	var srcs []*source
	if m.hasSources {
		// The sources close when the method returns, before its result is
		// sent; the page's send rejects from then on. The hooks have been
		// set since Bind named the type.
		defer func() {
			if hooks := sourceHooksPtr.Load(); hooks != nil {
				hooks.close(srcs)
			}
		}()
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
			log.Printf("mygo: panic in %s.%s: %v\n%s", m.service, m.name, r, debug.Stack())
		}
	}()
	if m.direct != nil {
		if r := runners.Load(); r != nil {
			return r.direct(ctx, m, args)
		}
		return m.direct(ctx, args)
	}
	in := make([]reflect.Value, 0, len(m.params)+2)
	if m.recv.IsValid() {
		in = append(in, m.recv)
	}
	if m.ctx {
		in = append(in, reflect.ValueOf(ctx))
	}
	last := len(m.params) - 1
	for i, t := range m.params {
		if m.chans[i] {
			// The page passes the id of its channel.
			var id int64
			if i < len(args) {
				id, _ = readInt64(args[i])
			}
			if id <= 0 {
				return nil, fmt.Errorf("invalid argument %d: not a Channel", i+1)
			}
			c := w.newChannel(page, ctx, cancel, id, token)
			chans = append(chans, c)
			v := reflect.New(t.Elem())
			v.Interface().(channelParam).init(c)
			in = append(in, v)
			continue
		}
		if m.sources[i] {
			// The page passes the id of its source.
			var id int64
			if i < len(args) {
				id, _ = readInt64(args[i])
			}
			if id <= 0 {
				return nil, fmt.Errorf("invalid argument %d: not a Source", i+1)
			}
			hooks := sourceHooksPtr.Load()
			if hooks == nil {
				return nil, fmt.Errorf("invalid argument %d: not a Source", i+1)
			}
			s := hooks.newSource(w, page, ctx, id, token)
			srcs = append(srcs, s)
			v := reflect.New(t.Elem())
			v.Interface().(sourceParam).init(s)
			in = append(in, v)
			continue
		}
		if m.variadic && i == last {
			for j := i; j < len(args); j++ {
				v, err := decodeArg(args[j], t.Elem(), j)
				if err != nil {
					return nil, err
				}
				in = append(in, v)
			}
			break
		}
		if i >= len(args) {
			in = append(in, reflect.Zero(t))
			continue
		}
		v, err := decodeArg(args[i], t, i)
		if err != nil {
			return nil, err
		}
		in = append(in, v)
	}
	// Middleware wraps only the invocation: the arguments decode once,
	// here, whatever their kind, and channels and sources close in the
	// defers above.
	// It gets a copy of in, which keeps in from escaping to the heap on
	// the path of apps without middleware.
	if r := runners.Load(); r != nil {
		return r.run(ctx, m, slices.Clone(in))
	}
	return m.invoke(in)
}

// invoke calls the method with its decoded arguments.
func (m *method) invoke(in []reflect.Value) (any, error) {
	out := m.fn.Call(in)
	if m.hasErr {
		if e := out[len(out)-1]; !e.IsNil() {
			return nil, e.Interface().(error)
		}
	}
	if m.result != nil {
		return out[0].Interface(), nil
	}
	return nil, nil
}

func decodeArg(raw rawValue, t reflect.Type, i int) (reflect.Value, error) {
	v := reflect.New(t)
	c, err := loadCodec()
	if err == nil {
		err = c.unmarshal(raw, v.Interface())
	}
	if err != nil {
		return reflect.Value{}, fmt.Errorf("invalid argument %d: %w", i+1, err)
	}
	return v.Elem(), nil
}

// rawValue is a JSON value that shares the bytes it was read from, which
// must outlive it unchanged: arguments, which can be large, go from the
// message to their parameters without being copied.
type rawValue []byte

// readInt64 reads raw as encoding/json/v2 reads an int64 with decodeOptions;
// null reads as 0.
func readInt64(raw rawValue) (int64, error) {
	r := jsonlite.NewReader(raw)
	r.Strict = true
	r.AllowInvalidUTF8 = true
	if null, err := r.Null(); null || err != nil {
		return 0, err
	}
	n, err := r.Int64()
	if err == nil {
		err = r.End()
	}
	return n, err
}

// readStringArg reads the argument i of a window's method as encoding/json/v2 reads
// a string with decodeOptions (invalid UTF-8 and lone surrogates read as
// U+FFFD); a missing argument and null read as "".
func readStringArg(args []rawValue, i int) (string, error) {
	if i >= len(args) {
		return "", nil
	}
	r := jsonlite.NewReader(args[i])
	r.Strict = true
	r.AllowInvalidUTF8 = true
	if null, err := r.Null(); null || err != nil {
		return "", err
	}
	s, err := r.String()
	if err == nil {
		err = r.End()
	}
	if err != nil {
		return "", fmt.Errorf("invalid argument %d: %w", i+1, err)
	}
	return s, nil
}

// callMessage is a call from the page: {"id":1,"k":"token","m":"Service.Method","a":[...]},
// with "cancel":true if the page may cancel it.
type callMessage struct {
	id     int64
	token  string
	name   string
	args   []rawValue // share the message
	cancel bool
}

// parseCall reads a call as encoding/json/v2 read it with decodeOptions into a
// struct of these members: names match exactly, a duplicate name is an error,
// invalid UTF-8 and lone surrogates read as U+FFFD, members of other names are
// skipped, and null leaves a member as it is.
func parseCall(raw []byte) (m callMessage, err error) {
	r := jsonlite.NewReader(raw)
	r.Strict = true
	r.AllowInvalidUTF8 = true
	if null, err := r.Null(); err != nil {
		return m, err
	} else if null {
		return m, r.End()
	}
	err = r.Object(func(key string) error {
		if key != "id" && key != "k" && key != "m" && key != "a" && key != "cancel" {
			return r.Skip()
		}
		if null, err := r.Null(); null || err != nil {
			return err
		}
		var err error
		switch key {
		case "id":
			m.id, err = r.Int64()
		case "k":
			m.token, err = r.String()
		case "m":
			m.name, err = r.String()
		case "a":
			m.args = []rawValue{}
			err = r.Array(func() error {
				v, err := r.Value()
				m.args = append(m.args, v)
				return err
			})
		case "cancel":
			m.cancel, err = r.Bool()
		}
		return err
	})
	if err == nil {
		err = r.End()
	}
	return m, err
}

// stringBytes returns the bytes of s without copying them. They must not
// be modified.
func stringBytes(s string) []byte { return unsafe.Slice(unsafe.StringData(s), len(s)) }

// handleCall decodes and runs a call from the page on the current
// goroutine, then queues the reply. Calls from untrusted pages are
// rejected.
func handleCall(w *Window, ctx context.Context, raw string, trusted bool) {
	m, err := parseCall(stringBytes(raw)) // shares raw
	var result any
	page := ctx // Keep the page identity separate from the call's context.
	if err == nil && m.cancel {
		// The page may cancel the call with a signal: the method gets a
		// context of its own, which the page cancels. The call is
		// remembered before it is made, so that it is remembered as run
		// when it ends, unless the page goes away while it runs: a cancel
		// that comes after the reply left for the page finds the id of a
		// call that ran, and is dropped.
		var cancel context.CancelFunc
		if ctx != nil {
			ctx, cancel = context.WithCancel(ctx)
			w.addCancel(m.id, m.token, cancel)
		}
		defer func() {
			w.removeCancel(m.id, m.token)
			if cancel != nil {
				cancel()
			}
		}()
	}
	if err != nil {
		log.Printf("mygo: malformed call from window %d: %v", w.id, err)
		if m.token == "" {
			return // nothing to address a reply to (the bridge sends id and k first)
		}
		err = fmt.Errorf("malformed call: %w", err)
	} else if w.untrusted {
		err = errors.New("this page is untrusted (PageOptions.Untrusted) and may not call Go methods")
	} else if !trusted {
		err = fmt.Errorf("this page is not allowed to call Go methods (see PageOptions.TrustedOrigins)")
	} else if mi := lookupMethod(m.name); mi == nil {
		err = notBound(m.name)
	} else {
		result, err = mi.call(w, page, ctx, m.token, m.args)
	}
	if page == nil {
		page = w.pageContext() // rejected on the main thread, with no page context
	}
	w.enqueue(encodeReply(m.id, m.token, page, result, err), false)
}

// refuseCall answers a call from a page that may not call Go methods. It
// reads only the call's id and token, which the bridge writes right after
// its type, as {"t":"call","id":1,"k":"token",...: the rest, the
// arguments above all, is never decoded, so a page cannot make the process
// decode a call of any size it may not make. A call written otherwise is
// dropped, which only a page's own script could do: the bridge never does.
func refuseCall(w *Window, raw string) {
	rest, ok := strings.CutPrefix(raw, `{"t":"call","id":`)
	if !ok {
		return
	}
	digits := 0
	for digits < len(rest) && digits < 16 && '0' <= rest[digits] && rest[digits] <= '9' {
		digits++
	}
	id, err := strconv.ParseInt(rest[:digits], 10, 64)
	if err != nil {
		return
	}
	rest, ok = strings.CutPrefix(rest[digits:], `,"k":"`)
	if !ok {
		return
	}
	// The bridge's token is letters and digits: one needing escapes is
	// not the bridge's.
	end := strings.IndexByte(rest[:min(len(rest), 64)], '"')
	if end < 0 || strings.IndexByte(rest[:end], '\\') >= 0 {
		return
	}
	err = errors.New("this page is not allowed to call Go methods (see PageOptions.TrustedOrigins)")
	if w.untrusted {
		err = errors.New("this page is untrusted (PageOptions.Untrusted) and may not call Go methods")
	}
	w.enqueue(encodeReply(id, rest[:end], w.pageContext(), nil, err), false)
}

var closeBrace = []byte("}")

func encodeReply(id int64, token string, doc context.Context, result any, err error) message {
	b := make([]byte, 0, 96)
	b = append(b, `{"t":"reply","id":`...)
	b = strconv.AppendInt(b, id, 10)
	b = append(b, `,"k":`...)
	b = jsonlite.AppendQuote(b, token)
	if err == nil {
		v, merr := encodeResult(result)
		if merr == nil {
			return message{head: append(b, `,"ok":true,"v":`...), value: v, tail: closeBrace, doc: doc}
		}
		err = fmt.Errorf("cannot encode result: %w", merr)
	}
	b = append(b, `,"ok":false,"e":`...)
	b = jsonlite.AppendQuote(b, err.Error())
	return message{head: append(b, '}'), doc: doc}
}

// encodeResult encodes the result of a call. Methods that return nothing, and the
// windows' own, need no codec. A MarshalJSON that panics makes an error.
func encodeResult(result any) (b []byte, err error) {
	defer func() {
		if p := recover(); p != nil {
			b, err = nil, fmt.Errorf("panic: %v", p)
		}
	}()
	switch v := result.(type) {
	case nil:
		return []byte("null"), nil
	case bool:
		return strconv.AppendBool(nil, v), nil
	}
	c, err := loadCodec()
	if err != nil {
		return nil, err
	}
	return c.marshal(result)
}

type callerKey struct{}

// CallerWindow returns the window whose page called a bound method, given
// the context.Context passed to that method, or whose page made a request
// to a custom scheme (protocol.Handle), given the request's Context: for the page
// of a web view (WebView), the window it is in. It returns nil for other
// contexts.
func CallerWindow(ctx context.Context) *Window {
	w, _ := ctx.Value(callerKey{}).(*Window)
	return w
}

// pageKey holds the calling page in the context of a call.
type pageKey struct{}

// CallerPage returns the page that called a bound method, given the
// context.Context passed to that method, or that made a request to a
// custom scheme (protocol.Handle), given the request's Context: the page of the
// calling window, or of a web view in it (WebView), whose window
// CallerWindow returns. It returns nil for other contexts.
func CallerPage(ctx context.Context) *Page {
	p, _ := ctx.Value(pageKey{}).(*Page)
	return p
}

// Event is a typed event the Go side sends to pages. Declare events at
// package level so `mygo generate` includes them in the TypeScript client:
//
//	var Progress = mygo.NewEvent[ProgressInfo]("progress")
//
//	Progress.Emit(win, ProgressInfo{Done: 1, Total: 3})
//
// and subscribe in the frontend with `events.progress.on(p => ...)`.
type Event[T any] struct {
	name string
}

// NewEvent declares an event with payload type T. Names must be unique;
// those starting with "mygo:" are reserved.
func NewEvent[T any](name string) *Event[T] {
	if strings.HasPrefix(name, "mygo:") {
		panic(fmt.Sprintf("mygo: event %q: names starting with \"mygo:\" are reserved", name))
	}
	t := reflect.TypeFor[T]()
	if err := validateType(t); err != nil {
		panic(fmt.Sprintf("mygo: event %q: %v", name, err))
	}
	pc, file, line, _ := runtime.Caller(1)
	linkClient()
	linkCodec()
	ipc.Lock()
	defer ipc.Unlock()
	for _, e := range ipc.events {
		if e.name == name {
			panic(fmt.Sprintf("mygo: event %q is already declared", name))
		}
	}
	ipc.events = append(ipc.events, &eventInfo{name: name, typ: t, pc: pc, file: file, line: line})
	return &Event[T]{name: name}
}

// Name returns the event name.
func (e *Event[T]) Name() string { return e.name }

// Emit sends the event to the page shown in w, or to the pages of the web
// views of a window showing native UI (WebView) but untrusted ones
// (PageOptions.Untrusted) and ones without bindings
// (WebViewOptions.NoBindings). Events sent before the page's DOM is ready are
// delivered once it is. A page the app does not trust (one that may not call
// Go methods, see PageOptions.TrustedOrigins) gets none.
func (e *Event[T]) Emit(w *Window, payload T) error {
	msg, err := encodeEvent(e.name, payload)
	if err != nil {
		return err
	}
	msg.app = true // for trusted pages only (Window.flush)
	if w.IsDestroyed() {
		return errDestroyed
	}
	if w.content {
		windows.Lock()
		views := append([]*Window(nil), w.webViews...)
		windows.Unlock()
		for _, v := range views {
			if !v.hostile() {
				v.enqueue(msg, true)
			}
		}
		return nil
	}
	w.enqueue(msg, true)
	if devTabs != nil {
		// The browser tabs of `mygo dev` stand in for the window.
		for _, t := range devTabs(w) {
			t.enqueue(msg, true)
		}
	}
	return nil
}

// devTabs returns the browser tabs of `mygo dev` (devbrowser.go) that
// stand in for w, or every tab for nil. Builds that serve no tabs, every
// build but `mygo dev`'s, leave it nil.
var devTabs func(w *Window) []*Window

// EmitPage sends the event to a page: of a window, or of a web view
// (WebView.Page), whether the app trusts it or not.
func (e *Event[T]) EmitPage(p *Page, payload T) error {
	msg, err := encodeEvent(e.name, payload)
	if err != nil {
		return err
	}
	if p == nil || p.w.IsDestroyed() {
		return errDestroyed
	}
	p.w.enqueue(msg, true)
	return nil
}

// Broadcast sends the event to every window, and the web views in them,
// but to untrusted pages (PageOptions.Untrusted), pages without bindings
// (WebViewOptions.NoBindings) and pages the app does not trust, as Emit.
func (e *Event[T]) Broadcast(payload T) error {
	msg, err := encodeEvent(e.name, payload)
	if err != nil {
		return err
	}
	msg.app = true // for trusted pages only (Window.flush)
	for _, w := range pageWindows() {
		if !w.hostile() {
			w.enqueue(msg, true)
		}
	}
	if devTabs != nil {
		for _, t := range devTabs(nil) {
			t.enqueue(msg, true)
		}
	}
	return nil
}

// encodeEvent encodes an event. A MarshalJSON that panics makes an error.
func encodeEvent(name string, payload any) (msg message, err error) {
	defer func() {
		if p := recover(); p != nil {
			msg, err = message{}, fmt.Errorf("mygo: cannot encode event %q: panic: %v", name, p)
		}
	}()
	c, err := loadCodec()
	var p []byte
	if err == nil {
		p, err = c.marshal(payload)
	}
	if err != nil {
		return message{}, fmt.Errorf("mygo: cannot encode event %q: %w", name, err)
	}
	return eventMessage(name, p), nil
}

// eventMessage is the message of the event name whose payload is p, JSON.
func eventMessage(name string, p []byte) message {
	b := make([]byte, 0, len(name)+32)
	b = append(b, `{"t":"event","n":`...)
	b = jsonlite.AppendQuote(b, name)
	b = append(b, `,"p":`...)
	return message{head: b, value: p, tail: closeBrace}
}

// The service mygo:window backs window.mygo.window in the page.
//
// Its methods are not bound like a service's: they take no reflection to list
// and no codec to read their one string, so an app that binds nothing links
// neither (and an app that does cannot shadow or list them).
var windowMethods = map[string]*method{}

func init() {
	window := func(name string, fn func(w *Window)) {
		windowMethods["mygo:window."+name] = &method{service: "mygo:window", name: name,
			direct: func(ctx context.Context, _ []rawValue) (any, error) {
				fn(CallerWindow(ctx))
				return nil, nil
			}}
	}
	window("Minimize", (*Window).Minimize)
	window("Maximize", (*Window).Maximize)
	window("Unmaximize", (*Window).Unmaximize)
	window("ToggleMaximize", (*Window).ToggleMaximize)
	window("ToggleFullScreen", (*Window).ToggleFullScreen)
	window("Close", (*Window).Close)
	windowMethods["mygo:window.IsMaximized"] = &method{service: "mygo:window", name: "IsMaximized",
		direct: func(ctx context.Context, _ []rawValue) (any, error) { return CallerWindow(ctx).IsMaximized(), nil }}
	windowMethods["mygo:window.SetTitle"] = &method{service: "mygo:window", name: "SetTitle",
		direct: func(ctx context.Context, args []rawValue) (any, error) {
			title, err := readStringArg(args, 0)
			if err != nil {
				return nil, err
			}
			CallerWindow(ctx).SetTitle(title)
			return nil, nil
		}}
}

var windowControls sync.Once

// BindWindowControls lets pages place their own windows: it binds the
// controls of currentWindow (mygo-runtime) beyond a title bar's, which are
// setSize, setPosition, getBounds, center, focus, isFocused, isMinimized,
// setFullScreen, isFullScreen, setAlwaysOnTop and isAlwaysOnTop. Each does
// what the Window method of its name does to the calling page's window, in
// DIPs; without BindWindowControls they reject. A title bar's controls
// (minimize, maximize, unmaximize, toggleMaximize, isMaximized,
// toggleFullScreen, close and setTitle) need no call, and an untrusted page
// reaches none of them (handleCall refuses it first).
//
// Only apps that call it link these controls. It is safe from any
// goroutine, and calls after the first do nothing.
func BindWindowControls() {
	windowControls.Do(func() {
		window := func(name string, fn func(ctx context.Context, args []rawValue) (any, error)) {
			windowMethods["mygo:window."+name] = &method{service: "mygo:window", name: name, direct: fn}
		}
		do := func(name string, f func(*Window)) {
			window(name, func(ctx context.Context, _ []rawValue) (any, error) {
				f(CallerWindow(ctx))
				return nil, nil
			})
		}
		is := func(name string, f func(*Window) bool) {
			window(name, func(ctx context.Context, _ []rawValue) (any, error) { return f(CallerWindow(ctx)), nil })
		}
		set := func(name string, f func(*Window, bool)) {
			window(name, func(ctx context.Context, args []rawValue) (any, error) {
				on, err := readBoolArg(args, 0)
				if err != nil {
					return nil, err
				}
				f(CallerWindow(ctx), on)
				return nil, nil
			})
		}
		xy := func(name string, f func(*Window, int, int)) {
			window(name, func(ctx context.Context, args []rawValue) (any, error) {
				a, err := readIntArg(args, 0)
				if err != nil {
					return nil, err
				}
				b, err := readIntArg(args, 1)
				if err != nil {
					return nil, err
				}
				f(CallerWindow(ctx), a, b)
				return nil, nil
			})
		}
		ipc.Lock()
		defer ipc.Unlock()
		is("IsMinimized", (*Window).IsMinimized)
		set("SetFullScreen", (*Window).SetFullScreen)
		is("IsFullScreen", (*Window).IsFullScreen)
		do("Focus", (*Window).Focus)
		is("IsFocused", (*Window).IsFocused)
		xy("SetSize", (*Window).SetSize)
		xy("SetPosition", (*Window).SetPosition)
		do("Center", (*Window).Center)
		set("SetAlwaysOnTop", (*Window).SetAlwaysOnTop)
		is("IsAlwaysOnTop", (*Window).IsAlwaysOnTop)
		window("GetBounds", func(ctx context.Context, _ []rawValue) (any, error) {
			r := CallerWindow(ctx).Bounds()
			return pageBounds{X: r.X, Y: r.Y, Width: r.Width, Height: r.Height}, nil
		})
	})
}

// readIntArg and readBoolArg read the argument i of a window's method as
// encoding/json/v2 reads an int and a bool; a missing argument is an error.
func readIntArg(args []rawValue, i int) (int, error) {
	if i >= len(args) {
		return 0, fmt.Errorf("invalid argument %d: missing", i+1)
	}
	n, err := readInt64(args[i])
	if err != nil {
		return 0, fmt.Errorf("invalid argument %d: %w", i+1, err)
	}
	return int(n), nil
}

func readBoolArg(args []rawValue, i int) (bool, error) {
	if i >= len(args) {
		return false, fmt.Errorf("invalid argument %d: missing", i+1)
	}
	r := jsonlite.NewReader(args[i])
	r.Strict = true
	b, err := r.Bool()
	if err == nil {
		err = r.End()
	}
	if err != nil {
		return false, fmt.Errorf("invalid argument %d: %w", i+1, err)
	}
	return b, nil
}

// pageBounds is a window's frame as a page reads it, in DIPs: the rectangle
// of Window.Bounds with the names a page reads, which Rectangle's own fields
// keep as Go has them, for the values that outlive the call.
type pageBounds struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}
