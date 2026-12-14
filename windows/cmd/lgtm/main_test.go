// SPDX-License-Identifier: Apache-2.0
package main
import (
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
)
func gitCommand(t *testing.T,dir string,args ...string){
 t.Helper();c:=exec.Command("git",args...);c.Dir=dir;b,e:=c.CombinedOutput();if e!=nil{t.Fatalf("git %v: %v %s",args,e,b)}
}
func testRepo(t *testing.T)(runner,string){
 t.Helper();d:=t.TempDir();gitCommand(t,d,"init","-q")
 gitCommand(t,d,"config","user.name","CI Tester");gitCommand(t,d,"config","user.email","ci@example.com")
 if e:=os.WriteFile(filepath.Join(d,"demo.go"),[]byte("package demo\n"),0600);e!=nil{t.Fatal(e)}
 gitCommand(t,d,"add",".");gitCommand(t,d,"commit","-qm","baseline")
 return runner{d},d
}
func TestChanges(t *testing.T){
 r,d:=testRepo(t)
 if e:=os.WriteFile(filepath.Join(d,"demo.go"),[]byte("package demo\n// updated\n"),0600);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(d,"extra.go"),[]byte("package demo\n// untracked\n"),0600);e!=nil{t.Fatal(e)}
 paths,e:=r.files();if e!=nil{t.Fatal(e)}
 if strings.Join(paths,",")!="demo.go,extra.go"{t.Fatal(paths)}
 diff,e:=r.diff(nil);if e!=nil{t.Fatal(e)}
 if !strings.Contains(diff,"updated")||!strings.Contains(diff,"untracked"){t.Fatal("missing diff")}
}
func TestRiskSignal(t *testing.T){
 r,d:=testRepo(t)
 if e:=os.WriteFile(filepath.Join(d,"app_test.go"),[]byte("package demo\n"),0600);e!=nil{t.Fatal(e)}
 gitCommand(t,d,"add",".");gitCommand(t,d,"commit","-qm","test")
 if e:=os.Remove(filepath.Join(d,"app_test.go"));e!=nil{t.Fatal(e)}
 c,e:=r.risk();if e!=nil{t.Fatal(e)}
 if c!=1{t.Fatalf("deleted tests should trigger exit 1, got %d",c)}
}
