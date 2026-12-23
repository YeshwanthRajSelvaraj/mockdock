//go:build js && wasm
package main
import("syscall/js";"github.com/YeshwanthRajSelvaraj/mockdock/mock")
func main(){
 js.Global().Set("reply",js.FuncOf(func(_ js.Value,a []js.Value)any{
 r,e:=mock.Compile(a[0].String());if e!=nil{return map[string]any{"error":e.Error()}}
 code,b:=r.Reply(a[1].String(),a[2].String());return map[string]any{"status":code,"body":b}
 }))
 select{}
}
