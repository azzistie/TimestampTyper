package main

import (
 "syscall"
 "unsafe"
 "time"
 "os"
 "path/filepath"
 "strings"
 "fmt"
 "runtime"
)
var u=syscall.NewLazyDLL("user32.dll")
var k=syscall.NewLazyDLL("kernel32.dll")
var register=u.NewProc("RegisterHotKey")
var unregister=u.NewProc("UnregisterHotKey")
var getmsg=u.NewProc("GetMessageW")
var send=u.NewProc("SendInput")
var keyState=u.NewProc("GetAsyncKeyState")
var box=u.NewProc("MessageBoxW")
func ptr(s string) uintptr { p,_:=syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(p)) }
func message(s string){box.Call(0,ptr(s),ptr("Timestamp Typer"),0x40)}
type msg struct { hwnd uintptr; message uint32; wparam,lparam uintptr; time uint32; x,y int32; private uint32 }
type input struct { kind uint32; pad uint32; vk,scan uint16; flags,stamp uint32; pad2 uint32; extra uintptr; tail [8]byte }
func typeText(s string){ for _,c:=range syscall.StringToUTF16(s) { if c==0 {continue}; a:=[2]input{{kind:1,scan:c,flags:4},{kind:1,scan:c,flags:6}}; r,_,_:=send.Call(2,uintptr(unsafe.Pointer(&a[0])),unsafe.Sizeof(a[0])); if r!=2 {return} } }
func main(){runtime.LockOSThread(); m,_,e:=k.NewProc("CreateMutexW").Call(0,0,ptr("Local\\TimestampTyper_2026")); if m==0 || e==syscall.Errno(183){message("Timestamp Typer is already running or could not start.");return}; defer k.NewProc("CloseHandle").Call(m)
 exe,_:=os.Executable(); path:=filepath.Join(filepath.Dir(exe),"timestamp.ini"); cfg:=map[string]string{"hotkey":"Ctrl+Alt+T","format":"yyyy-MM-dd HH:mm:ss"}; if b,e:=os.ReadFile(path);e==nil {for _,l:=range strings.Split(string(b),"\n"){p:=strings.SplitN(strings.TrimSpace(l),"=",2);if len(p)==2 {cfg[strings.ToLower(strings.TrimSpace(p[0]))]=strings.TrimSpace(p[1])}}} else {os.WriteFile(path,[]byte("hotkey=Ctrl+Alt+T\r\nformat=yyyy-MM-dd HH:mm:ss\r\n"),0644)}
 var mod uintptr=0x4000; var vk uintptr; for _,p:=range strings.Split(strings.ToUpper(cfg["hotkey"]),"+"){p=strings.TrimSpace(p);switch p {case "CTRL","CONTROL":mod|=2;case "ALT":mod|=1;case "SHIFT":mod|=4;case "WIN":mod|=8;default:if len(p)==1 && ((p[0]>='A'&&p[0]<='Z')||(p[0]>='0'&&p[0]<='9')){vk=uintptr(p[0])} else {var n int;if _,e:=fmt.Sscanf(p,"F%d",&n);e==nil&&n>=1&&n<=12{vk=uintptr(0x6f+n)}}}}
 if vk==0 || mod==0x4000 {message("Invalid hotkey in timestamp.ini. Use Ctrl+Alt+T or similar.");return}; r,_,_:=register.Call(0,1,mod,vk);if r==0{message("Hotkey unavailable. Change hotkey in timestamp.ini and restart.");return};defer unregister.Call(0,1)
 r,_,_ = register.Call(0,2,0x4003,0x51);if r!=0{defer unregister.Call(0,2)}
 for {var msg msg; r,_,_:=getmsg.Call(uintptr(unsafe.Pointer(&msg)),0,0,0);if int32(r)<=0{return};if msg.message!=0x312{continue};if msg.wparam==2{return};if msg.wparam!=1{continue}; now:=time.Now(); deadline:=time.Now().Add(3*time.Second);for {down:=false;for _,v:=range []uintptr{0x10,0x11,0x12,0x5b,0x5c,vk}{s,_,_:=keyState.Call(v);if s&0x8000!=0{down=true}};if !down{break};if time.Now().After(deadline){break};time.Sleep(10*time.Millisecond)};if time.Now().After(deadline){continue};f:=cfg["format"];var s string;switch strings.ToLower(f){case "unix":s=fmt.Sprint(now.Unix());case "unix_ms":s=fmt.Sprint(now.UnixMilli());default:s=now.Format(strings.NewReplacer("yyyy","2006","MM","01","dd","02","HH","15","mm","04","ss","05","SSS","000").Replace(f))};typeText(s) }
}
