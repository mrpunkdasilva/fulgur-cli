package agents

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// HasAgy reports whether the `agy` CLI binary is available on PATH.
func HasAgy() bool {
	_, err := exec.LookPath("agy")
	return err == nil
}

// RunOptions configures a headless `agy` execution.
type RunOptions struct {
	OpalaRoot string
	WorkDir   string
	ResumeID  string
	Role      string
	Project   string
	Model     string
	Mode      string // auto | accept-edits | plan
	Prompt    string
}

// StreamEvent represents a parsed NDJSON event from `agy --output-format stream-json`.
type StreamEvent struct {
	Event          string `json:"event"`
	ConversationID string `json:"conversation_id"`
	StepUpdate     *struct {
		ConversationID string  `json:"conversation_id"`
		StepIndex      int     `json:"step_index"`
		State          string  `json:"state"`
		StepType       string  `json:"step_type"`
		TextDelta      string  `json:"text_delta"`
		DurationSec    float64 `json:"duration_seconds"`
	} `json:"step_update,omitempty"`
	Result *struct {
		ConversationID string  `json:"conversation_id"`
		Status         string  `json:"status"`
		Response       string  `json:"response"`
		DurationSec    float64 `json:"duration_seconds"`
		NumTurns       int     `json:"num_turns"`
	} `json:"result,omitempty"`
}

// RunResult summarizes a completed `agy` invocation.
type RunResult struct {
	ConversationID string
	Status         string
	Response       string
	DurationSec    float64
	ChangedFiles   []string
}

// RunAgy executes `agy -p ... --output-format stream-json` and emits events as they stream.
func RunAgy(ctx context.Context, opts RunOptions, onEvent func(StreamEvent)) (RunResult, error) {
	mode := opts.Mode
	if mode == "" {
		mode = "auto"
	}
	fullPrompt := opts.Prompt
	if opts.ResumeID == "" && opts.Role != "" {
		fullPrompt = BuildPrompt(opts.Role, opts.Project, opts.Prompt)
	}

	args := []string{
		"-p", fullPrompt,
		"--output-format", "stream-json",
		"--mode", mode,
	}
	if opts.ResumeID != "" {
		args = append(args, "--resume", opts.ResumeID)
	}
	if opts.Model != "" {
		args = append(args, "--model", opts.Model)
	}
	if opts.OpalaRoot != "" && opts.WorkDir != opts.OpalaRoot {
		args = append(args, "--add-dir", opts.OpalaRoot)
	}

	cmd := exec.CommandContext(ctx, "agy", args...)
	if opts.WorkDir != "" {
		cmd.Dir = opts.WorkDir
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return RunResult{}, err
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return RunResult{}, err
	}

	if err := cmd.Start(); err != nil {
		return RunResult{}, err
	}

	var stderrBuf strings.Builder
	stderrDone := make(chan struct{})
	go func() {
		defer close(stderrDone)
		sc := bufio.NewScanner(stderrPipe)
		for sc.Scan() {
			stderrBuf.WriteString(sc.Text())
			stderrBuf.WriteByte('\n')
		}
	}()

	var res RunResult
	var respBuilder strings.Builder
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ev StreamEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			continue
		}
		if ev.ConversationID != "" && res.ConversationID == "" {
			res.ConversationID = ev.ConversationID
		}
		if ev.StepUpdate != nil && ev.StepUpdate.TextDelta != "" {
			respBuilder.WriteString(ev.StepUpdate.TextDelta)
		}
		if ev.Result != nil {
			if ev.Result.ConversationID != "" {
				res.ConversationID = ev.Result.ConversationID
			}
			res.Status = ev.Result.Status
			res.DurationSec = ev.Result.DurationSec
			if ev.Result.Response != "" {
				res.Response = ev.Result.Response
			}
		}
		if onEvent != nil {
			onEvent(ev)
		}
	}

	<-stderrDone
	waitErr := cmd.Wait()
	if res.Response == "" {
		res.Response = strings.TrimSpace(respBuilder.String())
	}
	if opts.WorkDir != "" {
		res.ChangedFiles = GitChangedFiles(opts.WorkDir)
	}
	if waitErr != nil && res.Response == "" {
		errMsg := strings.TrimSpace(stderrBuf.String())
		if errMsg == "" {
			errMsg = waitErr.Error()
		}
		return res, fmt.Errorf("agy exited: %s", errMsg)
	}
	return res, nil
}

// GitChangedFiles returns `git status -s` lines for a directory (if it's a git repo).
func GitChangedFiles(dir string) []string {
	if dir == "" {
		return nil
	}
	if _, err := exec.LookPath("git"); err != nil {
		return nil
	}
	out, err := exec.Command("git", "-C", dir, "status", "-s").Output()
	if err != nil {
		return nil
	}
	var files []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			files = append(files, line)
		}
	}
	if len(files) > 20 {
		files = files[:20]
	}
	return files
}

// GitRecentCommits returns up to `limit` recent `git log --oneline` entries.
func GitRecentCommits(dir string, limit int) []string {
	if dir == "" {
		return nil
	}
	if limit <= 0 {
		limit = 5
	}
	out, err := exec.Command("git", "-C", dir, "log", fmt.Sprintf("-n%d", limit), "--oneline").Output()
	if err != nil {
		return nil
	}
	var commits []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			commits = append(commits, line)
		}
	}
	return commits
}

// ResolveProjectDir returns the project directory under <root>/projects/<slug>, or root.
func ResolveProjectDir(root, project string) string {
	if root == "" {
		return "."
	}
	if project != "" {
		p := filepath.Join(root, "projects", project)
		return p
	}
	return root
}
