// SPDX-License-Identifier: Apache-2.0
package main

import (
 "errors"
 "os"
 "strings"
 "testing"
)

func TestTerminalSanitizer(t *testing.T){
 bad:="safe\x1b[2J\a\u202e\u009b\xff\n"
 clean:=sanitizeText(bad)
 for _,part:=range []string{"\\u001B","\\u0007","\\u202E","\\u009B","\\xFF"}{
  if !strings.Contains(clean,part){t.Fatalf("missing %q in %q",part,clean)}
 }
 if strings.ContainsRune(clean,'\x1b')||strings.ContainsRune(clean,'\u202e'){t.Fatal("terminal control not removed")}
}
func TestGitOutputBounded(t *testing.T){
 b:=&boundedBuffer{max:4}
 if n,err:=b.Write([]byte("1234"));err!=nil||n!=4{t.Fatal(n,err)}
 if n,err:=b.Write([]byte("ABCDE"));n!=0||!errors.Is(err,errOutputLimit)||!b.exceeded{t.Fatal(n,err)}
 if b.Len()!=4{t.Fatal("buffer exceeded limit")}
}
func TestGitEnvironmentIsolation(t *testing.T){
 t.Setenv("GIT_CONFIG_COUNT","1")
 t.Setenv("GIT_CONFIG_KEY_0","core.fsmonitor")
 t.Setenv("GIT_CONFIG_VALUE_0","true")
 t.Setenv("GIT_EXTERNAL_DIFF","bad")
 for _,item:=range safeGitEnv(){
  if strings.HasPrefix(item,"GIT_CONFIG_KEY_0=")||strings.HasPrefix(item,"GIT_CONFIG_VALUE_0=")||strings.HasPrefix(item,"GIT_EXTERNAL_DIFF=")||item=="GIT_CONFIG_COUNT=1"{t.Fatal("injected git environment:",item)}
 }
}
func TestReadOnlyAllowlist(t *testing.T){
 _,dir:=testRepo(t)
 for _,args:=range [][]string{
  {"-C",dir,"push","origin","main"},
  {"-C",dir,"config","core.fsmonitor","danger"},
  {"-C",dir,"diff","--ext-diff"},
  {"-C"},
 }{
  if status:=run(args);status!=2{t.Fatalf("expected blocked: %v got %d",args,status)}
 }
}
func TestConfiguredFsmonitorDisabled(t *testing.T){
 r,dir:=testRepo(t)
 gitCommand(t,dir,"config","core.fsmonitor","definitely-missing-fsmonitor-executable")
 if _,err:=r.git("status","--short");err!=nil{t.Fatal("fsmonitor config affected status:",err)}
 if _,err:=r.diff(nil);err!=nil{t.Fatal("unexpected diff failure:",err)}
}
func TestNoSymlinkTargetPreview(t *testing.T){
 r,dir:=testRepo(t)
 target:=dir+string(os.PathSeparator)+"secret.txt"
 if err:=os.WriteFile(target,[]byte("SECRET_DATA"),0600);err!=nil{t.Fatal(err)}
 link:=dir+string(os.PathSeparator)+"link.txt"
 if err:=os.Symlink(target,link);err!=nil{t.Skipf("symlink unavailable: %v",err)}
 if s:=r.preview("link.txt");strings.Contains(s,"SECRET_DATA"){t.Fatal("untracked symlink target exposed")}
}
