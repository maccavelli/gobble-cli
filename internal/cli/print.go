package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/maccavelli/gobble-cli/acpclient"
	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/internal/cli/term"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/personality"
)

// closeWait bounds session/close and the agent's shutdown after a turn, as
// the client waits for them. The server side needs no longer: a close's own
// wait for its runs is bounded by acpserver's closeWait, and once the
// connection's input ends a close's or a cancelled turn's wait ends at once,
// Agent.Close finishing it within exitWait (0089-MADR MR2, L21, L22).
const closeWait = 2 * time.Second

// printResult is the json format's object and stream-json's last line
// (0008-MADR D9, 0005-MADR "Print mode"). Error is set only when
// session/prompt failed; stopReason is then "error" (owner's decision of
// 2026-10-05). When the agent's error carried gobble's data, Error is its
// message and ErrorData the data: the provider, the limit and when it
// lifts (0049-MADR Q3 (a)).
type printResult struct {
	Type       string            `json:"type,omitzero"`
	Text       string            `json:"text"`
	StopReason string            `json:"stopReason"`
	Usage      *acpclient.Usage  `json:"usage"`
	Cost       *acpclient.Cost   `json:"cost"`
	SessionID  string            `json:"sessionId"`
	Error      string            `json:"error,omitzero"`
	ErrorData  *acpext.ErrorData `json:"errorData,omitzero"`
}

// headerType and resultType are stream-json's own line types.
const (
	headerType = "session"
	resultType = "result"
)

// sessionHeader is stream-json's first line.
type sessionHeader struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	Cwd       string `json:"cwd"`
	Timestamp string `json:"timestamp"`
}

// printSink collects a print-mode turn. In stream-json it writes each
// update's params as one line, holding back any that arrive before the
// session header is written.
type printSink struct {
	out    *Output
	stream bool
	now    func() time.Time
	// voice speaks the sink's own lines; nil is boring (0022-PLAN P1).
	// voiceNamed makes the voice _gobble/personality names (0022-PLAN P3).
	voice      *personality.Voice
	voiceNamed func(string) *personality.Voice

	mu      sync.Mutex
	text    strings.Builder
	cost    *acpclient.Cost
	usage   *acpclient.ContextUsage
	clock   turnClock
	started bool
	held    [][]byte
	err     error
}

// newPrintSink is print mode's sink, in the session's voice (0022-PLAN P2,
// P3).
func newPrintSink(e *runEnv, c *ChatCmd, cwd string) *printSink {
	return &printSink{out: e.out, stream: c.OutputFormat == "stream-json", now: e.now, voice: e.runVoice(cwd), voiceNamed: e.voiceNamed}
}

func (s *printSink) on(u acpclient.Update) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch u.Kind {
	case acpclient.KindAgentText:
		s.clock.token(s.now())
		s.text.WriteString(u.Text)
	case acpclient.KindThought:
		s.clock.token(s.now())
	case acpclient.KindUsage:
		c := u.Context
		s.usage = &c
		if c.Cost != nil {
			s.cost = c.Cost
		}
	case acpclient.KindRetry:
		// On stderr, and never in stream-json, whose lines are session/update
		// params (0005-PLAN F5-1 decision 5).
		if line, ok := retryLine(s.voice, u.Retry); ok {
			s.out.Notef("%s", line)
		}
		return
	case acpclient.KindCompaction:
		// As a retry's (0005-PLAN F5-2 decision 9).
		if line, ok := compactionLine(s.voice, u.Compaction); ok {
			s.out.Notef("%s", line)
		}
		return
	case acpclient.KindPersonality:
		// Never in stream-json, as a retry's.
		s.voice = s.voiceNamed(u.Personality.Name)
		return
	}
	if !s.stream {
		return
	}
	line := append(append([]byte(nil), u.Params...), '\n')
	if !s.started {
		s.held = append(s.held, line)
		return
	}
	s.write(line)
}

func (s *printSink) write(b []byte) {
	if s.err == nil {
		s.err = s.out.Result(b)
	}
}

// begin starts the turn's clock and writes stream-json's header and the
// updates held back for it.
func (s *printSink) begin(id, cwd string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.started = true
	s.clock.start = s.now()
	if !s.stream {
		return
	}
	s.writeJSON(sessionHeader{Type: headerType, ID: id, Cwd: cwd, Timestamp: s.now().UTC().Format(time.RFC3339)})
	for _, b := range s.held {
		s.write(b)
	}
	s.held = nil
}

// writeJSON writes one of gobble's own stream-json lines, the header or the
// result. It does not escape <, >, & or U+2028 and U+2029, where the
// session/update lines between them, the SDK's bytes, do: two styles in one
// stream, by 0039-MADR D16, and no byte a script reads changed by it.
func (s *printSink) writeJSON(v any) {
	b, err := jsonx.Marshal(v)
	if err != nil {
		if s.err == nil {
			s.err = fmt.Errorf("encode output: %w", err)
		}
		return
	}
	s.write(append(b, '\n'))
}

// runPrint runs one turn and prints it in the chosen format (0008-MADR D9),
// mapping the outcome to D10's codes.
func runPrint(e *runEnv, c *ChatCmd, p Prompt, cwd, base string) (err error) {
	ctx := e.ctx
	e.noteUntrusted(cwd)
	sink := newPrintSink(e, c, cwd)
	// Nobody can answer a question: tool calls are declined, and the
	// level-5 personality's question too (0022-MADR D10). Only stream-json
	// reads each update's params.
	conn, err := e.startAgentWith(ctx, e.printPermission, sink.stream, false)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := conn.Close(); cerr != nil {
			e.out.Warnf("%v", cerr)
		}
	}()
	sess, _, err := openSession(ctx, conn, c.sessionChoice(), cwd, base, sink.on)
	if err != nil {
		return err
	}
	defer func() {
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeWait)
		defer cancel()
		if cerr := sess.Close(cctx); cerr != nil && ctx.Err() == nil {
			e.out.Warnf("%v", cerr)
		}
	}()
	sink.begin(sess.ID(), cwd)
	// A cancelled ctx (a signal) makes the SDK send session/cancel itself.
	res, perr := sess.Prompt(ctx, clientPrompt(p))
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	if errors.Is(perr, acpclient.ErrImagesUnsupported) {
		return failf("the agent does not accept images (%s)", imageNames(p))
	}
	return finishPrint(e, c, sink, sess.ID(), res, perr)
}

// finishPrint writes the result and decides the exit: a failed request and
// an unrequested cancel exit 1 (D10).
func finishPrint(e *runEnv, c *ChatCmd, sink *printSink, id string, res acpclient.Result, perr error) error {
	sink.mu.Lock()
	defer sink.mu.Unlock()
	sink.clock.end = e.now()
	text := term.Sanitize(sink.text.String())
	r := printResult{Text: text, StopReason: res.StopReason, Usage: res.Usage, Cost: sink.cost, SessionID: id}
	if perr != nil {
		r.StopReason, r.Error = "error", perr.Error()
		if pe, ok := errors.AsType[*acpclient.PromptError](perr); ok {
			r.Error, r.ErrorData = pe.Error(), &pe.Data
		}
	}
	switch c.OutputFormat {
	case "json":
		sink.writeJSON(r)
	case "stream-json":
		r.Type = resultType
		sink.writeJSON(r)
	default:
		if text != "" && perr == nil {
			sink.write([]byte(strings.TrimRight(text, "\n") + "\n"))
		}
	}
	if sink.err != nil {
		return sink.err
	}
	if c.Stats {
		line := statusLine(sink.clock, sink.usage, res, true, e.out.caps.Err, glyphsFor(e.out.caps), sink.voice)
		if _, err := io.WriteString(e.out.err, dimmed(line, e.out.caps.Err.Color)+"\n"); err != nil {
			return fmt.Errorf("write stderr: %w", err)
		}
	}
	switch {
	case errors.Is(perr, acpclient.ErrAuthRequired):
		return &exitError{code: ExitAuth, msg: e.authMessage()}
	case perr != nil:
		return failf("%v", perr)
	case res.StopReason == "cancelled":
		return failf("the agent cancelled the turn")
	}
	return nil
}

// clientPrompt is the composed input as ACP content: its stdin and files
// as marked text blocks, then its words, or a typed line as it is.
func clientPrompt(p Prompt) acpclient.Prompt {
	cp := acpclient.Prompt{Text: p.Text}
	if len(p.Context) > 0 {
		cp = acpclient.Prompt{Context: p.Context, Text: p.Words}
	}
	for _, img := range p.Images {
		cp.Images = append(cp.Images, acpclient.Image{MIME: img.MIME, Data: img.Data})
	}
	return cp
}

func imageNames(p Prompt) string {
	names := make([]string, 0, len(p.Images))
	for _, img := range p.Images {
		names = append(names, img.Name)
	}
	return strings.Join(names, ", ")
}
