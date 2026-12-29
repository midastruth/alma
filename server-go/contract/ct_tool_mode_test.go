//go:build contract

package contract

import (
	"os"
	"strings"
	"testing"
	"time"
)

// A chat's permission mode, set while its first command waits: the card is
// answered, the next commands run unasked, and "ask" brings the cards back.
// Another chat asks all along (X: @LockUrLep). Run with CT_TOOL_APPROVAL=ask.
func TestCtToolMode(t *testing.T) {
	if os.Getenv("ALMA_CT_SERVER") == "node" {
		t.Skip("the modes are the Go server's")
	}
	r := newAPRig(t)
	const p = "/api/handoff/tool-approvals/grants"
	mode := func(tid string) any { return dig(r.c.get(p+"?threadId="+esc(tid)).Want(200).Obj(), "modes", tid) }
	set := func(tid, to string) {
		t.Helper()
		at := r.ap.mark()
		r.c.put(p, map[string]any{"threadId": tid, "mode": to}).Want(200)
		r.ap.waitFor(at, 10*time.Second, "mode "+to, func(m map[string]any) bool {
			return isType("mode")(m) && m["threadId"] == tid && m["mode"] == to
		})
	}

	card := func(at int, callID string) string {
		t.Helper()
		return str(dig(r.ap.waitFor(at, 30*time.Second, "show "+callID, func(m map[string]any) bool {
			return isType("show")(m) && dig(m, "request", "metadata", "toolCallId") == callID
		}), "request", "requestId"))
	}

	at := r.ap.mark()
	const cmd2 = "kill -0 2147483645 || echo ct-mode-two"
	tid, mark := r.turn("ct-mode", apBash("call_md1", apCmd), apBash("call_md2", cmd2))
	id := card(at, "call_md1")
	if m := mode(tid); m != nil {
		t.Fatalf("a new chat's mode %v", m)
	}
	set(tid, "bypass")
	r.ap.waitFor(at, 10*time.Second, "resolved", func(m map[string]any) bool {
		return isType("resolved")(m) && dig(m, "decision", "requestId") == id && dig(m, "decision", "approved") == true
	})
	r.completed(mark, tid)
	for _, m := range r.ap.since(at) {
		if isType("show")(m) && dig(m, "request", "requestId") != id {
			t.Fatalf("full access still asked: %v", m)
		}
	}
	res := r.results("call_md2")
	if !strings.Contains(res["call_md1"], "ct-kill-done") || !strings.Contains(res["call_md2"], "ct-mode-two") {
		t.Fatalf("results %v", res)
	}
	if m := mode(tid); m != "bypass" {
		t.Fatalf("mode %v", m)
	}

	// Another chat asks. On auto the waiting card is answered, and only a
	// command that can destroy work still asks.
	at = r.ap.mark()
	tid2, mark2 := r.turn("ct-mode-other", apBash("call_md3", apCmd), apBash("call_md4", "rm -rf ./ct-mode-nothing-here"))
	card(at, "call_md3")
	set(tid2, "auto")
	r.answer(card(at, "call_md4"), map[string]any{"action": "deny"})
	r.completed(mark2, tid2)
	if res := r.results("call_md4"); !strings.Contains(res["call_md3"], "ct-kill-done") {
		t.Fatalf("auto results %v", res)
	}

	set(tid, "ask")
	if m := mode(tid); m != nil && m != "ask" {
		t.Fatalf("back to ask, mode %v", m)
	}
	set(tid2, "ask")
}
