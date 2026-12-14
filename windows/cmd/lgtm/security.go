// SPDX-License-Identifier: Apache-2.0
package main

import (
    "bytes"
    "context"
    "errors"
    "fmt"
    "os"
    "os/exec"
    "strings"
    "time"
    "unicode"
    "unicode/utf8"
)

const (
    maxGitOutput = 8 << 20
    maxGitError = 32 << 10
    maxDiffOutput = 8 << 20
    gitTimeout = 30 * time.Second
)

var errOutputLimit = errors.New("Git output exceeds the configured safety limit")

// boundedBuffer rejects oversized Git output WHILE it is being written,
// rather than first buffering the full output in memory.
type boundedBuffer struct {
    bytes.Buffer
    max int
    exceeded bool
}
func (b *boundedBuffer) Write(p []byte) (int,error) {
    if b.Len()+len(p)>b.max {
        n:=b.max-b.Len()
        if n>0 {_,_=b.Buffer.Write(p[:n])}
        b.exceeded=true
        return n,errOutputLimit
    }
    return b.Buffer.Write(p)
}

// Repository-controlled text must never reach a terminal as escape sequences.
// Escape C0, DEL, C1, Bidi_Control, and malformed UTF-8.
func sanitizeText(s string) string {
    var out strings.Builder
    out.Grow(len(s))
    for len(s)>0 {
        ch,size:=utf8.DecodeRuneInString(s)
        s=s[size:]
        switch {
        case ch==utf8.RuneError && size==1: out.WriteString("\\xFF")
        case ch=='\n'||ch=='\t': out.WriteRune(ch)
        case ch<0x20||ch==0x7f||(ch>=0x80&&ch<=0x9f): fmt.Fprintf(&out,"\\u%04X",ch)
        case unicode.Is(unicode.Bidi_Control,ch):fmt.Fprintf(&out,"\\u%04X",ch)
        default:out.WriteRune(ch)
        }
    }
    return out.String()
}

// Ignore ambient Git configuration injection and disable optional actions.
// Only local repository metadata required to display changes is consulted.
func safeGitEnv() []string {
    result:=make([]string,0,len(os.Environ())+8)
    for _,item:=range os.Environ() {
        name,_,ok:=strings.Cut(item,"=")
        if !ok {continue}
        name=strings.ToUpper(name)
        if strings.HasPrefix(name,"GIT_")||name=="SSH_ASKPASS" {continue}
        result=append(result,item)
    }
    return append(result,
        "GIT_CONFIG_NOSYSTEM=1",
        "GIT_CONFIG_GLOBAL="+os.DevNull,
        "GIT_CONFIG_SYSTEM="+os.DevNull,
        "GIT_CONFIG_COUNT=0",
        "GIT_ATTR_NOSYSTEM=1",
        "GIT_TERMINAL_PROMPT=0",
        "GIT_NO_REPLACE_OBJECTS=1",
        "GIT_OPTIONAL_LOCKS=0")
}

func (r runner) git(args ...string) ([]byte,error) {
    ctx,cancel:=context.WithTimeout(context.Background(),gitTimeout)
    defer cancel()
    safeArgs:=append([]string{
        "--no-optional-locks",
        "-c","core.fsmonitor=false",
        "-c","core.hooksPath="+os.DevNull,
        "-c","core.pager=cat",
        "-c","pager.status=false",
        "-c","diff.external=",
    },args...)
    command:=exec.CommandContext(ctx,"git",safeArgs...)
    command.Dir=r.dir
    command.Env=safeGitEnv()
    stdout:=&boundedBuffer{max:maxGitOutput}
    stderr:=&boundedBuffer{max:maxGitError}
    command.Stdout=stdout
    command.Stderr=stderr
    err:=command.Run()
    if stdout.exceeded||stderr.exceeded {return nil,errOutputLimit}
    if ctx.Err()!=nil {return nil,fmt.Errorf("Git command timed out after %s",gitTimeout)}
    if err!=nil{return nil,fmt.Errorf("Git failed: %w: %s",err,sanitizeText(stderr.String()))}
    return stdout.Bytes(),nil
}
