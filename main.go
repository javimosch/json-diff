package main
import ("encoding/json";"fmt";"os";"strings")
func main() {
	if len(os.Args) < 3 { fmt.Fprintln(os.Stderr,"Usage: json-diff <file1> <file2>"); os.Exit(1) }
	a := loadFile(os.Args[1])
	b := loadFile(os.Args[2])
	fmt.Printf("{\n  \"files\": [\"%s\",\"%s\"],\n  \"diffs\": [\n", os.Args[1], os.Args[2])
	first := true
	diff("", a, b, &first)
	fmt.Println("\n  ]\n}")
}
func loadFile(path string) any {
	data, err := os.ReadFile(path)
	if err != nil { fmt.Fprintln(os.Stderr,"Error reading",path,":",err); os.Exit(1) }
	var v any
	if err := json.Unmarshal(data, &v); err != nil { fmt.Fprintln(os.Stderr,"JSON error in",path,":",err); os.Exit(1) }
	return v
}
func diff(prefix string, a, b any, first *bool) {
	switch va := a.(type) {
	case map[string]any:
		vb, ok := b.(map[string]any)
		if !ok { addDiff(prefix, a, b, first); return }
		all := make(map[string]bool)
		for k := range va { all[k] = true }
		for k := range vb { all[k] = true }
		for k := range all {
			p := prefix
			if p != "" { p += "." }
			p += k
			v1, inA := va[k]
			v2, inB := vb[k]
			if !inA { addDiff(p, "MISSING", v2, first) }
			if !inB { addDiff(p, v1, "MISSING", first) }
			if inA && inB { diff(p, v1, v2, first) }
		}
	case []any:
		vb, ok := b.([]any)
		if !ok { addDiff(prefix, a, b, first); return }
		max := len(va)
		if len(vb) > max { max = len(vb) }
		for i := 0; i < max; i++ {
			p := fmt.Sprintf("%s[%d]", prefix, i)
			if i >= len(va) { addDiff(p, "MISSING", vb[i], first); continue }
			if i >= len(vb) { addDiff(p, va[i], "MISSING", first); continue }
			diff(p, va[i], vb[i], first)
		}
	default:
		if fmt.Sprintf("%v", a) != fmt.Sprintf("%v", b) {
			addDiff(prefix, a, b, first)
		}
	}
}
func addDiff(path string, a, b any, first *bool) {
	if !*first { fmt.Println(",") }; *first = false
	va, _ := json.Marshal(a)
	vb, _ := json.Marshal(b)
	fmt.Printf("    {\"path\":\"%s\",\"from\":%s,\"to\":%s}", path, va, vb)
}
