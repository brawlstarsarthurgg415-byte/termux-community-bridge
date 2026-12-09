package doctor

import (
 "fmt"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strconv"
 "strings"
 "syscall"
)

type Check struct { Name string \`json:\"name\"\`; Present bool \`json:\"present\"\`; Value string \`json:\"value,omitempty\"\`; Details string \`json:\"details,omitempty\"\` }
type Report struct { Version string \`json:\"version\"\`; GOOS string \`json:\"goos\"\`; Architecture string \`json:\"architecture\"\`; Android bool \`json:\"android\"\`; Termux bool \`json:\"termux\"\`; TermuxPrefix string \`json:\"termux_prefix,omitempty\"\`; Home string \`json:\"home,omitempty\"\`; MemoryTotal string \`json:\"memory_total,omitempty\"\`; MemoryAvailable string \`json:\"memory_available,omitempty\"\`; DiskFree string \`json:\"disk_free,omitempty\"\`; Checks []Check \`json:\"checks\"\`; Notes []string \`json:\"notes\"\` }
var commands=[]string{"pkg","apt","git","curl","wget","proot","proot-distro","qemu-system-aarch64","qemu-system-x86_64","docker","node","npm","go","python","ssh","termux-wake-lock"}
func Run() Report {
 prefix:=os.Getenv("PREFIX"); home,_:=os.UserHomeDir(); _,err:=os.Stat("/system/build.prop"); android:=err==nil || os.Getenv("ANDROID_ROOT")!=""
 r:=Report{Version:"0.1.0",GOOS:runtime.GOOS,Architecture:runtime.GOARCH,Android:android,Termux:strings.Contains(prefix,"/com.termux/"),TermuxPrefix:prefix,Home:home,Checks:[]Check{},Notes:[]string{"Read-only checks: no packages are installed and no services are started.","A detected executable does not prove that its service is running.","Compatibility must be tested per app and device; universal compatibility is not assumed."}}
 r.MemoryTotal,r.MemoryAvailable=memoryInfo(); if home!="" { r.DiskFree=diskFree(home) }
 for _,name:=range commands { p,e:=exec.LookPath(name); c:=Check{Name:name,Present:e==nil}; if e==nil { c.Value=p } else { c.Details="not found in PATH" }; r.Checks=append(r.Checks,c) }; return r
}
func Print(w io.Writer,r Report){
 fmt.Fprintf(w,"Termux Community Bridge %s\\nPlatform: %s/%s | Android: %t | Termux: %t\\n",r.Version,r.GOOS,r.Architecture,r.Android,r.Termux)
 if r.TermuxPrefix!="" { fmt.Fprintf(w,"PREFIX: %s\\n",r.TermuxPrefix) }; if r.Home!="" { fmt.Fprintf(w,"HOME: %s\\n",r.Home) }; if r.MemoryTotal!="" { fmt.Fprintf(w,"Memory: %s total | %s available\\n",r.MemoryTotal,r.MemoryAvailable) }; if r.DiskFree!="" { fmt.Fprintf(w,"Disk free: %s\\n",r.DiskFree) }
 fmt.Fprintln(w,"\\nCommands:"); for _,c:=range r.Checks { s:="missing"; if c.Present { s="found" }; fmt.Fprintf(w,"  %-24s %s",c.Name,s); if c.Value!="" { fmt.Fprintf(w," (%s)",c.Value) }; fmt.Fprintln(w) }; fmt.Fprintln(w,"\\nNotes:"); for _,n:=range r.Notes { fmt.Fprintf(w,"  - %s\\n",n) }
}
func memoryInfo()(string,string){ b,e:=os.ReadFile("/proc/meminfo"); if e!=nil{return "",""}; m:=map[string]string{}; for _,line:=range strings.Split(string(b),"\\n"){ f:=strings.Fields(line); if len(f)>=2&&(f[0]=="MemTotal:"||f[0]=="MemAvailable:"){ if n,e:=strconv.ParseInt(f[1],10,64);e==nil{m[f[0]]=formatBytes(n*1024)} } }; return m["MemTotal:"],m["MemAvailable:"] }
func diskFree(p string)string{ a,e:=filepath.Abs(p);if e!=nil{return ""};var s syscall.Statfs_t;if syscall.Statfs(a,&s)!=nil{return ""};return formatBytes(int64(s.Bavail)*int64(s.Bsize)) }
func formatBytes(n int64)string{if n<0{return "unknown"};const u=1024;if n<u{return fmt.Sprintf("%d B",n)};d,x:=int64(u),0;for v:=n/u;v>=u;v/=u{d*=u;x++};return fmt.Sprintf("%.1f %ciB",float64(n)/float64(d),"KMGTPE"[x])}
