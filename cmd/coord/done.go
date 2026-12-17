package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// coord done finishes one Task in one command: the note that records why
// (with --key; a decision with --decided-by), the Result, and the close, in
// that order, each as note, result-set and close make it, with their checks
// and read-backs. What all three would check before writing is checked
// first, once: the repository, that the number is a Task, the note and the
// Result, the Result section, and the Task's claim. A rerun after a stop
// finishes the rest: the note is skipped when the thread holds it, the
// Result when the body reads as written, and a Task closed with that Result
// gets only a note it does not hold. It takes one Task: several are several
// commands.
//
// A done GitHub cannot take is queued whole, as the command it is, once:
// the push runs it again, with every check, against GitHub as it is then,
// so it writes nothing a done run at that moment would refuse, and a
// refusal there stops every step after it. A step it wrote before the stop
// is found written.

// The note's text, as --note, --note-line or --note-file gave it.
var (
	noteArg      string
	noteSet      bool
	noteLineOpts []string
	noteFile     string
)

// bodyNamed names the body in a message instead of bodyWhere's words: the
// option a step of coord done read it from.
var bodyNamed string

// doneStep is one write of coord done, with the globals the command that
// makes it alone reads.
type doneStep struct {
	name         string
	body, where  string
	key, decided string
	section      string
	inline       bool
	reason       string
}

var (
	doneSteps  []*doneStep
	doneAt     int                    // the step in progress
	doneReplay map[string]interface{} // this command as the outbox keeps it
	doneQueued *ev                    // its queued row, when a push runs it again
)

// setup gives the globals the step's command reads.
func (s *doneStep) setup() {
	bodyFile, bodyInline, bodyNamed = s.body, s.inline, s.where
	key, keySet, decidedBy = s.key, s.key != "", s.decided
	section, reason = s.section, s.reason
}

// enter makes this command the step's command.
func (s *doneStep) enter() {
	s.setup()
	cmdName = s.name
}

// doneSetup makes coord done the step it is at, which is the kind the
// outbox shows for a done GitHub cannot take.
func doneSetup() { doneSteps[doneAt].enter() }

// doneTakes are the options coord done reads; any other is refused, as
// each command refuses the options it does not take.
var doneTakes = " --repo --actor --lead --desk --except --body --body-line --body-file --note --note-line --note-file --key --decided-by --reason --claude-sessions --host-sessions "

func cmdDone() {
	task := arg(0)
	needIssue(task)
	if len(args) > 1 {
		die("done finishes one Task, and got " + strconv.Itoa(len(args)) + ": run it once for each; nothing written")
	}
	a := os.Args[2:]
	for i := 0; i < len(a); i++ {
		if !strings.HasPrefix(a[i], "-") {
			continue
		}
		if !strings.Contains(doneTakes, " "+a[i]+" ") {
			die("unknown option " + a[i])
		}
		if strings.Contains(valueOpts, " "+a[i]+" ") {
			i++
		}
	}
	if leadOpt != "" {
		checkLeadID()
	}
	closeAs := map[string]string{"": "completed", "completed": "completed", "not-planned": "not_planned"}[reason]
	if closeAs == "" {
		die("--reason is completed or not-planned, got '" + reason + "'")
	}
	// The command as the outbox keeps it, read before a step changes what
	// it reads. Run again by a push, its queued row stays where it is until
	// the done ends, and each step records its own write.
	doneReplay = replayArgs()
	if replayID != "" && outEv != nil {
		doneQueued, outEv = outEv, nil
	}
	note := doneNote()
	result := doneResult()
	shut := &doneStep{name: "close", reason: reason}
	doneSteps = []*doneStep{result, shut}
	var build func([]byte) string
	var nb []byte
	if note != nil {
		doneSteps = append([]*doneStep{note}, doneSteps...)
		note.enter()
		build, nb = prepNote()
		note.key = key
	}
	result.enter()
	sec, rb := sectionText()
	if resultState(append([]string{"## Result"}, linesOf(string(rb))...)) != "ok" {
		die(bodyWhere() + " holds only a placeholder, and done closes the Task with the Result it writes: give the Result; nothing written")
	}

	// What every step would check before writing, checked once. A call
	// GitHub cannot take from here on queues this done.
	cmdName, doneAt = "done", 0
	current := issueJSON(task)
	if _, pr := current["pull_request"]; pr {
		die("#" + task + " is a pull request, not an Issue; nothing written")
	}
	if isMission(current) || leadIssueNum(jGet(current, "parent_issue_url")) == nil {
		what := "an Issue with no Mission"
		if isMission(current) {
			what = "a Mission"
		}
		die("#" + task + " is " + what + ", and done finishes a Task; write its note, Result and close one by one (note, result-set, close); nothing written")
	}
	result.setup()
	same := sameText(bodyOf(current), sectionNew(task, sec, rb, current, false))
	if isClosed(current) {
		if !same {
			errf("coord: #%s is closed with another Result; nothing written. Read it (coord show '#%s')\n", task, task)
			exit(3)
		}
		// Done before: a note not on the thread yet, and a claim left
		// behind.
		doneSteps = []*doneStep{shut}
		if note != nil {
			doneSteps = []*doneStep{note, shut}
		}
	}
	// The gate, as on close, once: it reads the claim and takes over one
	// whose session is not live, before anything is written.
	gateIssue, deskArmed, gateDone = current, leadWriter(), true
	leadGate()

	for doneAt = range doneSteps {
		s := doneSteps[doneAt]
		s.enter()
		switch s.name {
		case "note":
			postNote(task, build, nb, true)
		case "result-set":
			current = sectionSet()
		case "close":
			// The Issue as the Result's read-back, or the check before
			// the gate, last read it.
			closeIssue(task, closeAs, current)
		}
		stepDone()
	}
	// Each step recorded its own write: the queued done goes.
	if doneQueued != nil {
		cache.drop(doneQueued.id, false)
		doneQueued = nil
	}
}

// doneNote is the note step, or nil when no note is given.
func doneNote() *doneStep {
	n := 0
	for _, set := range []bool{noteSet, noteLineOpts != nil, noteFile != ""} {
		if set {
			n++
		}
	}
	switch {
	case n > 1:
		die("give --note, --note-line or --note-file, not two")
	case n == 0 && keySet:
		die("--key is the heading of the note: give its text with --note, --note-line or --note-file; nothing written")
	case n == 0 && decidedBy != "":
		die("--decided-by goes with the note that records the decision: give it with --key and --note; nothing written")
	case n == 0:
		return nil
	case !keySet:
		die("the note needs --key, its heading, which a rerun finds it by; nothing written")
	}
	s := &doneStep{name: "note", key: key, decided: decidedBy}
	if noteFile != "" {
		s.body, s.where = noteFile, noteFile
	} else {
		t, opt := noteArg, "--note"
		if noteLineOpts != nil {
			t, opt = strings.Join(noteLineOpts, "\n"), "--note-line"
		}
		if n := len([]rune(t)); n > maxInlineBody {
			die(fmt.Sprintf("%s holds %d characters, more than the %d it takes: write the note to a file and pass --note-file F instead; nothing written", opt, n, maxInlineBody))
		}
		tmp, err := os.CreateTemp("", "coord-note.")
		if err != nil {
			die("cannot write a scratch file")
		}
		addScratch(tmp.Name())
		tmp.WriteString(t)
		tmp.Close()
		s.body, s.where, s.inline = tmp.Name(), opt, true
	}
	return s
}

// doneResult is the Result step: the body main read from --body,
// --body-line or --body-file.
func doneResult() *doneStep {
	if bodyFile == "" {
		die("done needs the Task's Result: --body '<text>', --body-line or --body-file F; nothing written")
	}
	return &doneStep{name: "result-set", body: bodyFile, where: bodyWhere(), section: "Result", inline: bodyInline}
}

// stepDone settles a step's write in the outbox, as the end of its command
// does, before the next step records its own.
func stepDone() {
	if cache != nil && outOn && outEv != nil {
		cache.ack(outEv, outRef)
	}
	outEv, outSent, outRef = nil, false, ""
}
