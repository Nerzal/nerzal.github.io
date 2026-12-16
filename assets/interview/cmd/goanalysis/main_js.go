//go:build js && wasm

package main

import (
	"encoding/json"
	"fmt"
	"syscall/js"
)

var service *Service

// respond runs one request; a panic in the analysis must not end the Go program, so it becomes an error.
func respond(handle func() any) (response string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			response = fmt.Sprintf(`{"error":%q}`, fmt.Sprint(recovered))
		}
	}()
	if service == nil {
		return `{"error":"not initialised"}`
	}
	encoded, err := json.Marshal(map[string]any{"result": handle()})
	if err != nil {
		return fmt.Sprintf(`{"error":%q}`, err.Error())
	}
	return string(encoded)
}

func main() {
	// goAnalysisInit(bundle: Uint8Array, test: string, docs: string): string ("" or an error).
	js.Global().Set("goAnalysisInit", js.FuncOf(func(_ js.Value, args []js.Value) any {
		bundle := make([]byte, args[0].Get("length").Int())
		js.CopyBytesToGo(bundle, args[0])
		exportData, err := decodeBundle(bundle)
		if err == nil {
			service, err = NewService(exportData)
		}
		if err != nil {
			return err.Error()
		}
		service.SetTest(args[1].String())
		docs := map[string]string{}
		// Without docs hover and signature help still work, just without the text.
		_ = json.Unmarshal([]byte(args[2].String()), &docs)
		service.SetDocs(docs)
		return ""
	}))
	// goAnalysis(operation, source, cursor): JSON {"result": …} or {"error": …}.
	js.Global().Set("goAnalysis", js.FuncOf(func(_ js.Value, args []js.Value) any {
		source, cursor := args[1].String(), args[2].Int()
		return respond(func() any {
			switch args[0].String() {
			case "complete":
				return service.Complete(source, cursor)
			case "diagnose":
				return service.Diagnose(source)
			case "hover":
				return service.Hover(source, cursor)
			case "format":
				return service.Format(source)
			case "signature":
				return service.Signature(source, cursor)
			case "references":
				return service.References(source, cursor)
			}
			return nil
		})
	}))
	select {}
}
