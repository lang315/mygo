//go:build linux && !android && (amd64 || arm64)

package linux

import "strings"

// WebKitGTK 6.0 swaps web processes on every navigation to another site, and
// the page that is left runs its pagehide in its own process after the next
// page commits: what it posts then reaches the script message handler as if
// the next page had posted it, and the window takes the first hello after a
// commit. So the backend takes a hello only when the web view's document of
// the moment confirms that its bridge said it (helloGate), which a document
// that has been left cannot do: evaluate runs in the web view's main frame.

// ownHelloScript is the user script, for the top frame at document start and
// before the bridge, that remembers the secret of the first message the
// document posts, which is the bridge's hello (the bridge runs before any
// script of the page and posts its hello first), and lets the backend ask
// whether a secret is that one. The bridge binds the handler's postMessage as
// it starts, so it binds the function put here. A page sees no secret: the
// function says only whether the one it is given is the document's.
const ownHelloScript = `(function(){
var h=window.webkit&&window.webkit.messageHandlers&&window.webkit.messageHandlers.mygo;
if(!h)return;
var post=h.postMessage.bind(h),parse=JSON.parse,first=true,own="";
h.postMessage=function(m){
if(first){first=false;try{var k=parse(m).k;if(typeof k==="string")own=k}catch(e){}}
return post(m);
};
Object.defineProperty(window,"__mygoOwnHello",{value:function(k){return own!==""&&k===own}});
})();`

// helloPrefix starts the hello of a bridge (package mygo's helloPrefix).
const helloPrefix = `{"t":"hello",`

// helloSecret returns the secret a hello says, if msg is a hello of 32 hex
// digits, the only kind the window takes.
func helloSecret(msg string) (string, bool) {
	rest, ok := strings.CutPrefix(msg, helloPrefix+`"k":"`)
	if !ok || len(rest) != 34 || rest[32:] != `"}` {
		return "", false
	}
	k := rest[:32]
	for _, c := range []byte(k) {
		if !('0' <= c && c <= '9' || 'a' <= c && c <= 'f') {
			return "", false
		}
	}
	return k, true
}

// helloGate passes the messages of a web view on in order, holding a hello
// and those after it until the document confirms the hello's secret, and
// dropping a hello it does not confirm. The end of the page's load waits
// with the messages: the window settles the page's state (its theme color)
// when it loaded, after what its bridge said before. A navigation that
// commits while a hello is held drops the messages held, which the document
// left said. Main thread only.
type helloGate struct {
	// confirm asks the web view's document whether k is its bridge's secret,
	// and calls back with the answer.
	confirm func(k string, ok func(bool))
	// deliver passes a message on to the window.
	deliver func(msg string)
	// finished tells the window that the page finished loading.
	finished func()

	waiting bool       // a hello is being confirmed
	hello   string     // the hello being confirmed
	left    bool       // its document was left
	held    []gateItem // what came after it
}

// gateItem is a message, or the end of the page's load.
type gateItem struct {
	msg      string
	finished bool
}

// message takes a message the web view's handler received.
func (g *helloGate) message(msg string) { g.take(gateItem{msg: msg}) }

// loadFinished takes the end of the page's load, which comes after the
// messages held.
func (g *helloGate) loadFinished() { g.take(gateItem{finished: true}) }

func (g *helloGate) take(it gateItem) {
	if g.waiting {
		g.held = append(g.held, it)
		return
	}
	g.pass(it)
}

// committed takes the commit of a navigation in the main frame, before the
// window does: the messages held came before it, from the document left, and
// are dropped; the end of a load held is told now, before the commit.
func (g *helloGate) committed() {
	if !g.waiting {
		return
	}
	held := g.held
	g.held, g.left = nil, true
	for _, it := range held {
		if it.finished {
			g.finished()
		}
	}
}

// pass delivers it, unless it is a hello, which it holds and confirms.
func (g *helloGate) pass(it gateItem) {
	if it.finished {
		g.finished()
		return
	}
	msg := it.msg
	if !strings.HasPrefix(msg, helloPrefix) {
		g.deliver(msg)
		return
	}
	k, ok := helloSecret(msg)
	if !ok {
		return // the window takes no other hello
	}
	g.waiting, g.hello, g.left = true, msg, false
	g.confirm(k, g.confirmed)
}

// confirmed delivers the held hello if the document said it and was not left
// since, then passes on what came after it, until a hello is held again.
func (g *helloGate) confirmed(ok bool) {
	held := g.held
	g.held, g.waiting = nil, false
	if ok && !g.left {
		g.deliver(g.hello)
	}
	for i, it := range held {
		g.pass(it)
		if g.waiting {
			g.held = append(g.held, held[i+1:]...)
			return
		}
	}
}
