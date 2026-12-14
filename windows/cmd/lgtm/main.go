// SPDX-License-Identifier: Apache-2.0
// Native Windows preview companion. Not a port of the original Zig TUI.
package main

import (
 "bytes"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "sort"
 "strconv"
 "strings"
 "time"
 "unicode/utf8"
 "bufio"
)

const version="0.2.0-secure-preview"
type runner struct{ dir string }
func (r runner) root()(string,error){b,e:=r.git("rev-parse","--show-toplevel");return strings.TrimSpace(string(b)),e}
func (r runner) head()bool{_,e:=r.git("rev-parse","--verify","HEAD");return e==nil}
func (r runner) files()([]string,error){
 seen:=map[string]bool{}
 var paths []string
 a:=[]string{"-c","core.quotePath=false","diff","--name-only","-z","--no-renames","--no-ext-diff","--no-textconv"}
 if r.head(){a=append(a,"HEAD")}else{a=append(a,"--cached")}
 a=append(a,"--")
 b,e:=r.git(a...);if e!=nil{return nil,e}
 add:=func(b []byte){for _,s:=range bytes.Split(b,[]byte{0}){p:=string(s);if p!=""&&!seen[p]{seen[p]=true;paths=append(paths,p)}}}
 add(b)
 if !r.head(){b,e=r.git("ls-files","--modified","-z");if e!=nil{return nil,e};add(b)}
 b,e=r.git("ls-files","--others","--exclude-standard","-z");if e!=nil{return nil,e};add(b)
 if len(paths)>10000{return nil,fmt.Errorf("too many changed files (max 10000)")}
 sort.Strings(paths);return paths,nil
}
func (r runner) untracked()(map[string]bool,error){
 b,e:=r.git("ls-files","--others","--exclude-standard","-z");if e!=nil{return nil,e}
 m:=map[string]bool{}
 for _,s:=range bytes.Split(b,[]byte{0}){if len(s)>0{m[string(s)]=true}}
 return m,nil
}
func (r runner) preview(path string)string{
 root,e:=r.root();if e!=nil{return e.Error()+"\n"}
 full:=filepath.Join(root,filepath.FromSlash(path))
 info,e:=os.Lstat(full);if e!=nil{return fmt.Sprintf("untracked %s: %v\n",path,e)}
 if !info.Mode().IsRegular(){return fmt.Sprintf("untracked nonregular file: %s\n",path)}
 f,e:=os.Open(full);if e!=nil{return fmt.Sprintf("untracked %s: %v\n",path,e)}
 defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,65537));if e!=nil{return fmt.Sprintf("untracked %s: %v\n",path,e)}
 if bytes.IndexByte(b,0)>=0||!utf8.Valid(b){return fmt.Sprintf("untracked binary file: %s\n",path)}
 cut:=len(b)>65536;if cut{b=b[:65536]}
 var out strings.Builder
 fmt.Fprintf(&out,"--- /dev/null\n+++ b/%s (untracked)\n",path)
 for _,line:=range strings.Split(strings.TrimSuffix(string(b),"\n"),"\n"){fmt.Fprintf(&out,"+%s\n",line)}
 if cut{out.WriteString("[preview truncated]\n")}
 return out.String()
}
func (r runner) diff(files []string)(string,error){
 args:=[]string{"-c","core.quotePath=false","diff","--no-ext-diff","--no-textconv","--no-renames","--color=never"}
 if r.head(){args=append(args,"HEAD")}else{args=append(args,"--cached")}
 args=append(args,"--");args=append(args,files...)
 b,e:=r.git(args...);if e!=nil{return "",e}
 out:=string(b)
 if !r.head(){
  args:=[]string{"diff","--no-ext-diff","--no-textconv","--no-renames","--color=never","--"}
  args=append(args,files...)
  b,e=r.git(args...);if e!=nil{return "",e};out+=string(b)
 }
 m,e:=r.untracked();if e!=nil{return "",e}
 var selected []string
 if files==nil{for f:=range m{selected=append(selected,f)};sort.Strings(selected)}else{for _,f:=range files{if m[f]{selected=append(selected,f)}}}
 for _,f:=range selected{out+=r.preview(f);if len(out)>maxDiffOutput{return "",errOutputLimit}}
 if len(out)>maxDiffOutput{return "",errOutputLimit}
 return sanitizeText(out),nil
}
func isTest(p string)bool{
 p=strings.ToLower(strings.ReplaceAll(p,"\\","/"));base:=filepath.Base(p)
 return strings.Contains(p,"/test/")||strings.Contains(p,"/tests/")||strings.Contains(p,"/spec/")||strings.HasPrefix(base,"test_")||strings.Contains(base,"_test.")||strings.Contains(base,".test.")||strings.Contains(base,".spec.")
}
func isSource(p string)bool{
 switch strings.ToLower(filepath.Ext(p)){
 case ".go",".zig",".rs",".py",".c",".cc",".cpp",".h",".hpp",".java",".js",".jsx",".ts",".tsx",".cs",".rb":return true
 };return false
}
func (r runner) risk()(int,error){
 paths,e:=r.files();if e!=nil{return 2,e}
 a:=[]string{"diff","--name-status","-z","--no-ext-diff","--no-textconv","--no-renames"}
 if r.head(){a=append(a,"HEAD")}else{a=append(a,"--cached")}
 a=append(a,"--")
 b,e:=r.git(a...);if e!=nil{return 2,e}
 code:=0
 for i,entries:=0,bytes.Split(b,[]byte{0});i+1<len(entries);i+=2{
  status,path:=string(entries[i]),string(entries[i+1])
  if strings.HasPrefix(status,"D")&&isTest(path){fmt.Println("[HIGH] Deleted test file:",sanitizeText(path));code=1}
 }
 src,test:=false,false
 for _,p:=range paths{if isTest(p){test=true};if isSource(p)&&!isTest(p){src=true}}
 if src&&!test{fmt.Println("[INFO] Source changed without test-file changes; inspect manually.")}
 if code==0&&!src{fmt.Println("No basic test-risk signals found.")}
 fmt.Println("Heuristic only; NOT a malware scanner.")
 return code,nil
}
func (r runner) interactive()error{
 sc:=bufio.NewScanner(os.Stdin);idx:=0;all:=false;term:=""
 for{
  files,e:=r.files();if e!=nil{return e}
  if idx>=len(files){idx=0}
  fmt.Print("\x1b[2J\x1b[H")
  fmt.Printf("LGTM Windows %s | %d changed files\n",version,len(files))
  fmt.Println("n next | p previous | a all | /word highlight | r refresh | s status | q quit")
  for i,f:=range files{marker:=" ";if !all&&i==idx{marker=">"};fmt.Printf("%s %3d %s\n",marker,i+1,sanitizeText(f))}
  fmt.Println(strings.Repeat("-",72))
  var selected []string
  if !all&&len(files)>0{selected=[]string{files[idx]}}
  diff:=""
  if len(files)==0{diff="No changes"}else{diff,e=r.diff(selected);if e!=nil{return e}}
  for i,line:=range strings.Split(diff,"\n"){
   if i>=250{fmt.Println("[truncated; use lgtm diff for full output]");break}
   if term!=""&&strings.Contains(strings.ToLower(line),strings.ToLower(term)){line="\x1b[43;30m"+line+"\x1b[0m"}
   fmt.Println(line)
  }
  fmt.Print("command> ")
  if !sc.Scan(){return sc.Err()}
  c:=strings.TrimSpace(sc.Text())
  switch{
  case c=="q"||c=="quit":return nil
  case c=="n":idx++
  case c=="p":if idx>0{idx--}
  case c=="a":all=!all
  case c=="s":b,e:=r.git("status","--short");if e!=nil{return e};fmt.Printf("%s\npress Enter...",sanitizeText(string(b)));if !sc.Scan(){return sc.Err()}
  case strings.HasPrefix(c,"/"):term=sanitizeText(strings.TrimPrefix(c,"/"))
  default:if n,e:=strconv.Atoi(c);e==nil&&n>0{idx=n-1}
  }
 }
}
func main(){os.Exit(run(os.Args[1:]))}
func run(args []string)int{
 dir:=""
 if len(args)>0&&args[0]=="-C"{if len(args)<2{fmt.Fprintln(os.Stderr,"-C requires a path");return 2};dir=args[1];args=args[2:]}
 if len(args)>0{
  switch args[0]{
  case "-v","--version","version":fmt.Println("lgtm windows",version);return 0
  case "-h","--help","help":fmt.Println("lgtm [-C DIR] [diff|status|risk|watch [seconds]] (read-only; Git passthrough disabled)");return 0
  }
 }
 command:="";if len(args)>0{command=args[0]}
 switch command{
 case "","diff","status","risk","watch":
 default:fmt.Fprintln(os.Stderr,"Unknown/unsafe command blocked. Allowed: diff, status, risk, watch.");return 2
 }
 if (command=="diff"||command=="status"||command=="risk")&&len(args)>1{fmt.Fprintln(os.Stderr,"Extra command arguments are not allowed");return 2}
 if command=="watch"&&len(args)>2{fmt.Fprintln(os.Stderr,"Only one interval is permitted for watch");return 2}
 r:=runner{dir}
 if _,e:=r.root();e!=nil{fmt.Fprintln(os.Stderr,"not inside a trusted Git repository:",e);return 2}
 var err error
 switch command{
 case "":err=r.interactive()
 case "diff":var s string;s,err=r.diff(nil);if err==nil{fmt.Print(s)}
 case "status":var b []byte;b,err=r.git("-c","core.quotePath=true","status","--short","--untracked-files=all");if err==nil{fmt.Print(sanitizeText(string(b)))}
 case "risk":var c int;c,err=r.risk();if err==nil{return c}
 case "watch":
  seconds:=2
  if len(args)>1{seconds,err=strconv.Atoi(args[1]);if err!=nil||seconds<1||seconds>60{fmt.Fprintln(os.Stderr,"interval must be 1..60");return 2}}
  for{fmt.Print("\x1b[2J\x1b[H");fmt.Printf("Refreshing every %d seconds; Ctrl+C to stop\n",seconds)
   var s string;s,err=r.diff(nil);if err!=nil{break};fmt.Println(s);time.Sleep(time.Duration(seconds)*time.Second)}
 default:fmt.Fprintln(os.Stderr,"Unknown command blocked");return 2
 }
 if err!=nil{fmt.Fprintln(os.Stderr,err);return 2}
 return 0
}
