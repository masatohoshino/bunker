package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"time"
)

// recallLine is the first line of the MCP server's instructions, the one
// line Codex shows the model for a plugin's MCP server (it cuts at 250
// characters), so it alone carries when to look and that a miss may be a
// wording; the wording follows the start line measured in Task 822.
const recallLine = "Bunker memory holds the human's recorded decisions. Before you plan or change anything a recorded decision could bear on, search it with this tool; a decision may be worded otherwise, so try other words before concluding none exists."

// pawLine ends a find that holds a hit. A Codex reply often rests on find
// alone, with no skill loaded, so the mark's rule rides with what it marks.
const pawLine = "In your reply, end each sentence, line or heading that rests on these hits with 🐾 (U+1F43E), which marks what was read from Bunker memory.\n"

// noRecordLine answers a find that failed where this machine keeps no
// record. coord's own message there offers gh auth login, which an agent
// reading it through this tool started by itself; setup is the skill's,
// and signing in is the human's.
const noRecordLine = "No Bunker memory is set up here yet. To set one up, load the bunker-maintenance skill and follow its setup. Signing in to GitHub is the human's step: do not start a sign-in yourself.\n"

// recordHere says whether this machine keeps a record, as session-start
// decides it: the file BUNKER_DB names, else a local record or a cache of
// one on GitHub. It reads no record and reaches no network.
func recordHere() bool {
	p := os.Getenv("BUNKER_DB")
	return p != "" && isFile(p) || p == "" && (len(localRecords(dataDir())) > 0 || usedGitHub() != "")
}

// mcpVersions are the MCP protocol versions this server speaks; it answers
// a client asking for another with the newest, as the protocol's lifecycle
// says.
var mcpVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

// mcpFindLimit bounds one find: the server answers one request at a time,
// and Codex waits up to 300 seconds for a call.
const mcpFindLimit = 20 * time.Second

// cmdMCP serves the plugin's MCP server over stdio (newline-delimited
// JSON-RPC): its instructions are recallLine, when this machine keeps a
// record, and its one tool, find, runs this program's find, which may sync
// but sends no queued write (COORD_NO_PUSH). find is marked read-only,
// which Codex runs without asking (requires_mcp_tool_approval in
// its core/src/mcp_tool_call.rs): codex exec cancels any MCP call that
// would ask, and a plugin's server gets no "always allow".
func cmdMCP() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<16), 1<<20)
	out := json.NewEncoder(os.Stdout)
	fail := func(id json.RawMessage, code int, msg string) {
		if id == nil {
			id = json.RawMessage("null")
		}
		out.Encode(map[string]interface{}{"jsonrpc": "2.0", "id": id,
			"error": map[string]interface{}{"code": code, "message": msg}})
	}
	for in.Scan() {
		var m struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if json.Unmarshal(in.Bytes(), &m) != nil {
			fail(nil, -32700, "not a JSON-RPC message")
			continue
		}
		if m.ID == nil {
			continue
		}
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
			Name            string `json:"name"`
			Arguments       struct {
				Query string `json:"query"`
			} `json:"arguments"`
		}
		if len(m.Params) > 0 && json.Unmarshal(m.Params, &p) != nil {
			fail(m.ID, -32602, "params of the wrong type")
			continue
		}
		var res interface{}
		switch m.Method {
		case "initialize":
			v := mcpVersions[0]
			for _, s := range mcpVersions {
				if s == p.ProtocolVersion {
					v = s
				}
			}
			r := map[string]interface{}{"protocolVersion": v,
				"capabilities": map[string]interface{}{"tools": map[string]interface{}{}},
				"serverInfo":   map[string]string{"name": "bunker", "version": version}}
			if recordHere() {
				r["instructions"] = recallLine
			}
			res = r
		case "ping":
			res = map[string]interface{}{}
		case "tools/list":
			res = map[string]interface{}{"tools": []interface{}{map[string]interface{}{
				"name":        "find",
				"annotations": map[string]bool{"readOnlyHint": true},
				"description": "Search Bunker memory (decisions, Missions, Tasks, notes, the page) with two or three words, as coord find does; read a hit with coord show.",
				"inputSchema": map[string]interface{}{"type": "object", "required": []string{"query"},
					"properties": map[string]interface{}{"query": map[string]string{"type": "string", "description": "two or three words"}}},
			}}}
		case "tools/call":
			q := strings.TrimSpace(p.Arguments.Query)
			if p.Name != "find" || q == "" || strings.HasPrefix(q, "-") {
				fail(m.ID, -32602, "find takes a query of words")
				continue
			}
			self, _ := os.Executable()
			ctx, cancel := context.WithTimeout(context.Background(), mcpFindLimit)
			c := exec.CommandContext(ctx, self, "find", q)
			c.Env = append(os.Environ(), "COORD_NO_PUSH=1")
			killWhole(c)
			c.WaitDelay = time.Second
			var stdout, stderr bytes.Buffer
			c.Stdout, c.Stderr = &stdout, &stderr
			err := c.Run()
			b := append(stderr.Bytes(), stdout.Bytes()...)
			if ctx.Err() == context.DeadlineExceeded {
				b = []byte("find did not finish in 20 seconds (a slow sync with GitHub, say); try again, or run coord find in a shell")
			} else if err != nil && !recordHere() {
				b = []byte(noRecordLine)
			} else if err == nil && stdout.Len() > 0 && !strings.HasPrefix(stdout.String(), "nothing matches") {
				b = append(b, pawLine...)
			}
			cancel()
			res = map[string]interface{}{"content": []interface{}{map[string]string{"type": "text", "text": string(b)}},
				"isError": err != nil}
		default:
			fail(m.ID, -32601, "no method "+m.Method)
			continue
		}
		out.Encode(map[string]interface{}{"jsonrpc": "2.0", "id": m.ID, "result": res})
	}
	if in.Err() == bufio.ErrTooLong {
		fail(nil, -32700, "a message over 1 MiB; the server stops")
	}
}
