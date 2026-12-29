package toolapproval

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	"github.com/yetone/alma/server-go/internal/jsonx"
)

// A chat's own permission mode (X: @LockUrLep; GitHub: #438), as an agent's
// chat has one. It is kept as grants, in the same table as "Allow in This
// Chat", so it goes with the chat and an older server reads what it knows:
//
//   - ask: no grant; every tool that may do harm shows a card.
//   - auto: what "Allow in This Chat" gives, for each kind of tool at once.
//     A command that can destroy work still asks (destructiveBash).
//   - bypass: fullKey; nothing asks in this chat.
const (
	ModeAsk    = "ask"
	ModeAuto   = "auto"
	ModeBypass = "bypass"
)

// modeSources are the sources policyKeys gives an ":all" key.
var modeSources = []string{"bash", "acp", "ptc"}

func fullKey(threadID string) string { return "full:thread:" + threadID + ":all" }

func allKeys(threadID string) []string {
	out := make([]string, len(modeSources))
	for i, s := range modeSources {
		out[i] = s + ":thread:" + threadID + ":all"
	}
	return out
}

// keyMode is the mode a policy key stands for by itself. One command or one
// tool allowed for good leaves the chat asking for the others.
func keyMode(key string) string {
	switch {
	case strings.HasPrefix(key, "full:"):
		return ModeBypass
	case strings.HasSuffix(key, ":all") && !strings.Contains(key, ":command:") && !strings.Contains(key, ":tool:"):
		return ModeAuto
	}
	return ModeAsk
}

// Asks is whether a tool of this chat can show a card at all, with "" in a
// chat not made yet: a headless server decides by itself, "Auto-approve all
// tool requests" is on, or the chat is a channel's, a routine's or a trusted
// project's. A mode changes nothing there, and the clients offer none.
func (d *Dispatcher) Asks(threadID string) bool {
	if headlessPolicy() != "ask" {
		return false
	}
	db := d.database()
	return db == nil || !skipsGlobally(db) && (threadID == "" || !skipsThread(db, threadID))
}

// modeAllows is whether the chat's mode lets a request with these keys go.
// A member of a bot room works in a hidden thread of its own: the room's
// mode counts for it (what a chat was allowed for good is in keys itself).
func (d *Dispatcher) modeAllows(db *sql.DB, tid string, keys []string) bool {
	if d.granted(db, true, []string{fullKey(tid)}) {
		return true
	}
	room := d.shownIn(tid)
	return room != tid && (d.granted(db, true, []string{fullKey(room)}) || d.granted(db, true, keysIn(keys, tid, room)))
}

func (d *Dispatcher) shownIn(threadID string) string {
	if threadID != "" && d.ShownThread != nil {
		if s := d.ShownThread(threadID); s != "" {
			return s
		}
	}
	return threadID
}

// keysIn are a thread's policy keys as another thread's.
func keysIn(keys []string, from, to string) []string {
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = strings.Replace(k, ":thread:"+from+":", ":thread:"+to+":", 1)
	}
	return out
}

// Modes are the chats whose permission mode is not ask.
func (d *Dispatcher) Modes() map[string]string {
	out := map[string]string{}
	add := func(key, thread string) {
		m := keyMode(key)
		if thread == "" || m == ModeAsk || out[thread] == ModeBypass {
			return
		}
		out[thread] = m
	}
	d.mu.Lock()
	for k := range d.grants {
		add(k, grantThread(k))
	}
	d.mu.Unlock()
	if db := d.database(); db != nil {
		if rows, err := db.Query(`SELECT policy_key, thread_id FROM tool_approval_grants WHERE policy_key LIKE '%:all'`); err == nil {
			defer rows.Close()
			for rows.Next() {
				var key, id string
				if rows.Scan(&key, &id) == nil {
					add(key, id)
				}
			}
		}
	}
	return out
}

func (d *Dispatcher) database() *sql.DB {
	if d.DB == nil {
		return nil
	}
	return d.DB()
}

// SetMode switches a chat's permission mode. The cards it has waiting are
// answered when the new mode would not have asked.
func (d *Dispatcher) SetMode(threadID, mode string) error {
	if threadID == "" {
		return fmt.Errorf("threadId is required")
	}
	var keys []string
	switch mode {
	case ModeAsk:
		if err := d.Revoke(threadID); err != nil {
			return err
		}
		d.emitMode(threadID, mode)
		return nil
	case ModeAuto:
		keys = allKeys(threadID)
	case ModeBypass:
		keys = []string{fullKey(threadID)}
	default:
		return fmt.Errorf("unknown permission mode %q", mode)
	}
	if db := d.database(); db != nil {
		now := d.clock().UTC().Format("2006-01-02T15:04:05.000Z")
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if mode == ModeAuto {
			if _, err := tx.Exec(`DELETE FROM tool_approval_grants WHERE policy_key = ?`, fullKey(threadID)); err != nil {
				return err
			}
		}
		for _, k := range keys {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO tool_approval_grants (policy_key, thread_id, granted_at) VALUES (?, ?, ?)`, k, threadID, now); err != nil {
				return err
			}
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	// The waiting cards, and the chat each is shown in (a lane's: its room).
	d.mu.Lock()
	shown := make(map[string]string, len(d.pending))
	for _, e := range d.pending {
		shown[e.thread] = e.thread
	}
	d.mu.Unlock()
	for id := range shown {
		shown[id] = d.shownIn(id)
	}
	var waiting []string
	d.mu.Lock()
	if d.grants == nil {
		d.grants = map[string]bool{}
	}
	if mode == ModeAuto {
		delete(d.grants, fullKey(threadID))
	}
	for _, k := range keys {
		d.grants[k] = true
	}
	for id, e := range d.pending {
		if e.thread == "" || e.thread != threadID && shown[e.thread] != threadID {
			continue
		}
		ok := mode == ModeBypass
		for _, k := range keysIn(e.keys, e.thread, threadID) {
			ok = ok || d.grants[k]
		}
		if ok {
			waiting = append(waiting, id)
		}
	}
	d.mu.Unlock()
	for _, id := range waiting {
		d.finalize(id, Decision{Approved: true, Reason: "approved", Action: "allow_once"})
	}
	log.Printf("[ToolApproval] permission mode of %s: %s (%d waiting answered)", threadID, mode, len(waiting))
	d.emitMode(threadID, mode)
	return nil
}

// emitMode tells the other windows and phones; a client that does not know
// the frame leaves it.
func (d *Dispatcher) emitMode(threadID, mode string) {
	ev := jsonx.NewObject()
	ev.Set("type", "mode")
	ev.Set("threadId", threadID)
	ev.Set("mode", mode)
	d.emit(ev, nil)
}
