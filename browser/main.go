//go:build js && wasm
package main
import("syscall/js";"encoding/json";"github.com/YeshwanthRajSelvaraj/envcheck/check")
func main(){js.Global().Set("compareEnv",js.FuncOf(func(_ js.Value,a []js.Value)any{b,_:=json.Marshal(check.Compare(a[0].String(),a[1].String(),a[2].Bool()));return string(b)}));select{}}
